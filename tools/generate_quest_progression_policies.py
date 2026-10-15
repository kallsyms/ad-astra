#!/usr/bin/env python3
"""Compile reviewed quest proposals into finite PS3 progression policies.

This compiler preserves unresolved native predicates in its coverage report.
It does not convert display rewards or unknown runtime flags into grants.
"""
import argparse
import copy
import gzip
import hashlib
import json
from pathlib import Path
import re

from package_talent_upgrade_policies import decode_grid

ROOT = Path(__file__).resolve().parent.parent
VERSION = "ps3-1.24-quest-progression-v1"


def condition_tree(steps):
    stack = []
    binary = {3: "or", 4: "and", 6: "not-equal", 8: "equal", 9: "not-equal",
              12: "greater", 13: "greater-or-equal", 14: "less", 15: "less-or-equal"}
    for step in steps:
        opcode, operand = step["opcode"], int(step["operand"], 16)
        if opcode in (1, 10, 11):
            stack.append(({1: "flag", 10: "scalar", 11: "integer"}[opcode], operand))
        elif opcode in (2, 21):
            if not stack:
                raise ValueError("native predicate stack underflow")
            argument = stack.pop()
            stack.append(("integer", -argument[1]) if opcode == 21 and argument[0] == "integer"
                         else ("not" if opcode == 2 else "negate", argument))
        elif opcode in binary:
            if len(stack) < 2:
                raise ValueError("native predicate stack underflow")
            right, left = stack.pop(), stack.pop()
            stack.append((binary[opcode], left, right))
        else:
            raise ValueError(f"unqualified native predicate opcode {opcode}")
    if len(stack) != 1:
        raise ValueError("native predicate stack is not singular")
    return stack[0]


def eligibility(tree, flags, scalars, computed, predicates, allow_unknown=False):
    op = tree[0]
    if op in ("and", "or"):
        return {"allOf" if op == "and" else "anyOf": [
            eligibility(tree[1], flags, scalars, computed, predicates, allow_unknown),
            eligibility(tree[2], flags, scalars, computed, predicates, allow_unknown)]}
    if op == "not":
        return dict(not_=eligibility(tree[1], flags, scalars, computed, predicates, allow_unknown))
    if op == "flag":
        alternatives = []
        # Native time/class producers are predicates over current state. They
        # do not authorize a write to a persisted history or offer flag.
        if tree[1] in predicates:
            alternatives.append(copy.deepcopy(predicates[tree[1]]))
        if tree[1] in flags:
            source = flags[tree[1]]
            alternatives.append(dict(nativeFlags=[dict(runtimeID=tree[1], scope=source["scope"],
                sourceSlot=source["sourceSlot"], value=3)]))
        alternatives.extend(dict(progressions=[rule]) for rule in computed.get(tree[1], []))
        if not alternatives:
            if allow_unknown:
                return dict(unresolvedRuntimeFlags=[tree[1]])
            raise ValueError(f"unresolved runtime flag producer {tree[1]}")
        return alternatives[0] if len(alternatives) == 1 else dict(anyOf=alternatives)
    if op in ("equal", "not-equal", "less", "less-or-equal", "greater", "greater-or-equal"):
        if tree[1][0] != "scalar" or tree[2][0] != "integer":
            raise ValueError("unqualified scalar expression")
        runtime = tree[1][1]
        source = scalars.get(runtime)
        if not source or source["scope"] != "character_values":
            raise ValueError(f"unresolved runtime scalar producer {runtime}")
        return dict(nativeValues=[dict(runtimeID=runtime, sourceSlot=source["sourceSlot"],
            value=tree[2][1], comparison=op)])
    raise ValueError(f"unqualified predicate operation {op}")


def native_json_keys(value):
    if isinstance(value, list):
        return [native_json_keys(item) for item in value]
    if isinstance(value, dict):
        return {"not" if key == "not_" else key: native_json_keys(item) for key, item in value.items()}
    return value


def unresolved_flags(requirement):
    if isinstance(requirement, list):
        return {flag for child in requirement for flag in unresolved_flags(child)}
    if isinstance(requirement, dict):
        return set(requirement.get("unresolvedRuntimeFlags", [])) | {
            flag for child in requirement.values() for flag in unresolved_flags(child)}
    return set()


def turn_in_extras(tree, parent_scalar, order, objective_selectors):
    """Remove only predicates established by the exact owned-step intake.

    The DB validates the current step identity/order and the numeric objective
    baseline before accepting a manual action. Adjacent flags and every other
    condition remain separate eligibility facts.
    """
    if tree[0] == "equal" and tree[1][0] == "scalar" and tree[2][0] == "integer":
        selector, value = tree[1][1], tree[2][1]
        if (selector == parent_scalar and value == order) or (selector in objective_selectors and value == 0):
            return None
    if tree[0] == "and":
        left = turn_in_extras(tree[1], parent_scalar, order, objective_selectors)
        right = turn_in_extras(tree[2], parent_scalar, order, objective_selectors)
        if left is None:
            return right
        if right is None:
            return left
        return ("and", left, right)
    return tree


def normalize(base, taken):
    result = []
    for chain in base["chains"]:
        parent = chain["nativeParentState"]
        result.append(dict(hash=chain["publicHash"], name=chain["name"],
            scalar=parent["progressScalar"], flag=parent.get("completedRuntimeFlag", parent.get("adjacentRuntimeFlag", 0)),
            sources=["captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/rule-proposal-with-vendors.json"],
            acquisition=chain["acquisition"],
            steps=[dict(hash=step["publicHash"], kind=step["rawKind"],
                name=step["name"], order=step["order"], successor=step["successorHash"] or 0,
                manual=step["completion"]["trigger"].startswith("matching_native_vendor"),
                unresolved=False,
                selectors=[objective["selector"] for objective in step["objectives"]],
                joins=step["completion"].get("nativeEventJoins", [])) for step in chain["steps"]]))
    for chain in taken["chains"]:
        parent = chain["nativeParent"]
        result.append(dict(hash=chain["chainHash"], name=chain["name"],
            scalar=parent["parentProgressScalar"], flag=parent.get("parentCompletedRuntimeFlag", parent.get("adjacentRuntimeFlag", 0)),
            sources=["captures/ps3/analysis/20261014-taken-king-quest-progression-research/policy-proposal.json"],
            acquisition=chain["acquisition"],
            steps=[dict(hash=step["stepHash"], kind=step["rawKind"],
                name=step["name"], order=step["nativeOrderValue"], successor=step["successorHash"] or 0,
                manual=step["completionMode"] == "manual_vendor_action",
                unresolved=step["completionMode"] == "manual_vendor_purchase",
                selectors=[objective["selector"] for objective in step["objectives"]],
                joins=step.get("trigger", {}).get("bindings", [])) for step in chain["steps"]]))
    return result


def compile_catalog(chains, vendor_catalog, native_sources, reward_catalog, progression_flags, progressions, sale_recipes, flag_predicates, purchase_bindings, condition_acquisitions, combat_acquisitions, loot_bindings):
    vendors = {vendor["vendorIndex"]: vendor for vendor in vendor_catalog["vendors"]}
    flags = {flag["runtimeID"]: flag for flag in native_sources["flags"]}
    scalars = {scalar["runtimeID"]: scalar for scalar in native_sources["scalars"]}
    rewards = {reward["rawKind"]: reward for reward in reward_catalog["steps"]}
    recipes = {recipe["inputHash"]: recipe for recipe in sale_recipes["recipes"]}
    predicates = {rule["runtimeID"]: rule["eligibility"] for rule in flag_predicates["flags"]}
    known_progressions = {row["hash"] for row in progressions["progressions"]}
    computed = {}
    for progression in progression_flags["progressions"]:
        if progression["progressionHash"] in known_progressions:
            for rule in progression["rules"]:
                computed.setdefault(rule["runtimeFlag"], []).append(dict(
                    hash=progression["progressionHash"], minRank=rule["minRank"]))
    purchases_by_kind = {objective["rawKind"] for purchase in purchase_bindings["purchases"]
                         for objective in purchase["objectives"]}
    result = dict(version=1, chains=[], stages=[], transitions=[], acquisitions=[], purchases=[], lootDrops=[])
    coverage = dict(version=1, basis=VERSION, chains=[], limits=[
        "A transition policy requires genuine owned objective evidence; its presence does not establish a native event emitter.",
        "Parent stage writes require an existing trusted 1024-entry native baseline.",
        "The parent +0xa flag is retained as a predicate; completion/abandonment semantics are not inferred.",
        "Six legacy Path first offers use an explicit earned-availability preservation policy based on the owned source Super node's item-XP threshold. Captured grant-before-purchase timing rules out a purchased-node prerequisite; the exact first-grant threshold is reconstructed. Native node upgrades remain separate real requests; no acquisition policy grants a Super.",
        "Scattered Pack uses a physical world drop and real bound pickup. Deterministic qualifying drops, quantity 4 and the canonical Shiplink variant are preservation defaults, not recovered retail RNG."])
    for chain in chains:
        result["chains"].append(dict(public_hash=chain["hash"], steps=[dict(
            public_hash=step["hash"], raw_kind=step["kind"], name=step["name"],
            successor_hash=step["successor"]) for step in chain["steps"]]))
        status = dict(questHash=chain["hash"], name=chain["name"], steps=[], acquisition="unresolved-native-acceptance-predicate-or-producer")
        candidates = chain["acquisition"].get("nativeCandidates",
            chain["acquisition"].get("nativeStartStateEventCandidates", []))
        for candidate in candidates:
            vendor = vendors[candidate["vendorIndex"]]
            event = vendor["events"][candidate["eventIndex"]]
            try:
                requirement = native_json_keys(eligibility(condition_tree(event["condition"]), flags, scalars, computed, predicates, allow_unknown=True))
            except ValueError as error:
                status.setdefault("acquisitionGaps", []).append(str(error))
                continue
            if event["saleIndices"] != [-1] or not event["actions"]:
                status.setdefault("acquisitionGaps", []).append("inventory-based acceptance needs a separate purchase contract")
                continue
            action = event["actions"][0]
            acquisition = dict(id=f"native-vendor-{vendor['vendorIndex']}-{event['eventIndex']}-quest-{chain['hash']}",
                questHash=chain["hash"], startKind=chain["steps"][0]["kind"], definitionVersion=VERSION,
                vendorBindings=[dict(vendorIndex=vendor["vendorIndex"], eventIndex=event["eventIndex"],
                    actionIndex=0, saleIndex=-1, choiceHash=0, completionFlag=action["completionFlag"],
                    packageTag=vendor["packageTag"], packageSHA256=vendor["packageSHA256"])],
                eligibility=requirement, reacquire="never", sources=chain["sources"])
            scalar = scalars.get(chain["scalar"])
            if scalar and scalar["scope"] == "character_values":
                acquisition["nativeValues"] = [dict(runtimeID=scalar["runtimeID"],
                    sourceSlot=scalar["sourceSlot"], value=chain["steps"][0]["order"])]
            result["acquisitions"].append(acquisition)
            status["acquisition"] = "native-first-action-acceptance-policy"
            unknown = unresolved_flags(requirement)
            if unknown:
                status["acquisition"] = "native-offer-with-unresolved-prerequisite"
                status.setdefault("acquisitionGaps", []).extend(f"unresolved runtime flag producer {flag}" for flag in sorted(unknown))
        for index, step in enumerate(chain["steps"]):
            row = dict(rawKind=step["kind"], stepHash=step["hash"], name=step["name"])
            status["steps"].append(row)
            scalar = scalars.get(chain["scalar"])
            if scalar and scalar["scope"] == "character_values":
                result["stages"].append(dict(rawKind=step["kind"], nativeValue=dict(
                    runtimeID=scalar["runtimeID"], sourceSlot=scalar["sourceSlot"], value=step["order"])))
            if step["unresolved"] and step["kind"] not in purchases_by_kind:
                row["status"] = "unresolved-completion-source"
                continue
            policy = dict(rawKind=step["kind"], stepHash=step["hash"], questHash=chain["hash"],
                successorHash=step["successor"], trigger="vendor" if step["manual"] else "automatic",
                definitionVersion=VERSION, sources=chain["sources"])
            scalar = scalars.get(chain["scalar"])
            if scalar and scalar["scope"] == "character_values":
                value = chain["steps"][index+1]["order"] if index+1 < len(chain["steps"]) else -1
                policy["nativeValues"] = [dict(runtimeID=scalar["runtimeID"], sourceSlot=scalar["sourceSlot"], value=value)]
            if step["kind"] in rewards:
                policy["reward"] = copy.deepcopy(rewards[step["kind"]])
            if step["manual"]:
                bindings, sales = [], {}
                for join in step["joins"]:
                    vendor = vendors[join["vendorIndex"]]
                    event = vendor["events"][join["eventIndex"]]
                    if len(event["actions"]) != 1:
                        continue
                    action = event["actions"][0]
                    if action["completionFlag"] not in flags:
                        row.setdefault("unmappedActionFlags", []).append(action["completionFlag"])
                    extra = turn_in_extras(condition_tree(event["condition"]), chain["scalar"], step["order"], step["selectors"])
                    try:
                        event_eligibility = native_json_keys(eligibility(extra, flags, scalars, computed, predicates)) if extra else {}
                    except ValueError as error:
                        row.setdefault("turnInPredicateGaps", []).append(str(error))
                        continue
                    for sale_index in event["saleIndices"]:
                        sale = vendor["sales"][sale_index] if sale_index >= 0 else None
                        if sale is not None:
                            if (not sale["itemHash"] or sale["quantity"] <= 0 or
                                    any(not cost["hash"] or cost["quantity"] <= 0 for cost in sale["costs"])):
                                continue
                            if sale["prerequisites"]:
                                row.setdefault("nativeSalePrerequisites", []).append(dict(
                                    vendorIndex=vendor["vendorIndex"], saleIndex=sale_index,
                                    conditions=sale["prerequisites"]))
                            sales[sale["itemHash"]] = sale
                        binding = dict(vendorIndex=vendor["vendorIndex"], eventIndex=event["eventIndex"],
                            actionIndex=0, saleIndex=sale_index, choiceHash=0,
                            completionFlag=action["completionFlag"], packageTag=vendor["packageTag"],
                            packageSHA256=vendor["packageSHA256"])
                        if event_eligibility:
                            binding["eligibility"] = event_eligibility
                        if sale:
                            for prerequisite in sale["prerequisites"]:
                                try:
                                    requirement = native_json_keys(eligibility(condition_tree(prerequisite["condition"]), flags, scalars, computed, predicates))
                                    binding["eligibility"] = dict(allOf=[binding.get("eligibility", {}), requirement])
                                except ValueError as error:
                                    row.setdefault("nativeSalePredicateGaps", []).append(str(error))
                        bindings.append(binding)
                if not bindings:
                    row["status"] = "unresolved-action-source-or-reward-cost"
                    continue
                if step["kind"] in rewards:
                    # Keep the already accepted exact choice/cost policy.
                    policy["vendorBindings"] = copy.deepcopy(rewards[step["kind"]]["vendorBindings"])
                    by_tuple = {(binding["vendorIndex"], binding["eventIndex"], binding["actionIndex"], binding["saleIndex"]): binding for binding in bindings}
                    for binding in policy["vendorBindings"]:
                        source = by_tuple.get((binding["vendorIndex"], binding["eventIndex"], binding["actionIndex"], binding["saleIndex"]))
                        if source and source.get("eligibility"):
                            binding["eligibility"] = source["eligibility"]
                else:
                    policy["vendorBindings"] = bindings
                    if sales:
                        choices = len(sales) > 1
                        reward = dict(stepHash=step["hash"], rawKind=step["kind"], questHash=chain["hash"],
                            name=step["name"], vendorTurnIn=True, vendorBindings=bindings, sources=chain["sources"])
                        reward["choices" if choices else "items"] = [dict(hash=sale["itemHash"],
                            rawKind=sale["rawKind"], quantity=sale["quantity"], itemLevel=sale["itemLevel"], costs=sale["costs"]) for sale in sales.values()]
                        if not choices:
                            sale = next(iter(sales.values()))
                            recipe = recipes.get(sale["itemHash"])
                            if recipe:
                                if recipe["inputRawKind"] != sale["rawKind"] or sale["costs"]:
                                    raise ValueError("quest sale recipe identity/cost mismatch")
                                reward["items"] = copy.deepcopy(recipe["items"])
                                reward["basis"] = recipe["basis"]
                                if recipe.get("glimmer"):
                                    reward["glimmer"] = recipe["glimmer"]
                                reward["saleItemHash"] = recipe["inputHash"]
                                reward["saleRawKind"] = recipe["inputRawKind"]
                                reward["sources"] = reward["sources"] + recipe["sources"]
                        if choices:
                            for binding in bindings:
                                if binding["saleIndex"] >= 0:
                                    binding["choiceHash"] = vendors[binding["vendorIndex"]]["sales"][binding["saleIndex"]]["itemHash"]
                        policy["reward"] = reward
                row["status"] = "native-vendor-transition"
            else:
                row["status"] = "owned-objective-transition"
            result["transitions"].append(policy)
        coverage["chains"].append(status)
    # Cross-parent grants are separate acquisition policies. The Amanda
    # capture observes the first edge in the same normal transaction; the
    # Hive-to-Garden edge is an explicit retail preservation rule.
    by_name = {chain["name"]: chain for chain in chains}
    by_kind = {policy["rawKind"]: policy for policy in result["transitions"]}
    fall = by_name["Nothing Left but the Fall"]
    introductions = [by_name[name] for name in ("A Titan Rises", "A Hunter Rises", "A Warlock Rises")]
    rules = [dict(id="campaign-after-class-introduction", target=fall,
        eligibility=dict(anyOf=[dict(class_=class_type, completedQuests=[chain["hash"]])
            for class_type, chain in enumerate(introductions)]), predecessors=introductions),
        dict(id="campaign-after-against-hive", target=by_name["Fruit of the Garden"],
            eligibility=dict(completedQuests=[by_name["Against the Hive"]["hash"]]),
            predecessors=[by_name["Against the Hive"]])]
    for rule in rules:
        target = rule["target"]
        requirement = rule["eligibility"]
        # Python's reserved keyword spelling is only an implementation detail.
        for branch in requirement.get("anyOf", []):
            branch["class"] = branch.pop("class_")
        policy = dict(id=rule["id"], questHash=target["hash"], startKind=target["steps"][0]["kind"],
            definitionVersion=VERSION, eligibility=requirement, reacquire="never", sources=target["sources"])
        scalar = scalars.get(target["scalar"])
        if scalar and scalar["scope"] == "character_values":
            policy["nativeValues"] = [dict(runtimeID=scalar["runtimeID"], sourceSlot=scalar["sourceSlot"], value=target["steps"][0]["order"])]
        result["acquisitions"].append(policy)
        for predecessor in rule["predecessors"]:
            final = by_kind.get(predecessor["steps"][-1]["kind"])
            if final:
                final.setdefault("acquisitions", []).append(rule["id"])
    # The first Vanguard introduction also grants the full class Legend chain.
    # Titan's paired grant is captured; the Warlock walkthrough corroborates
    # the shared class tutorial behavior. Short alternative Legend definitions
    # are not independent quests to grant alongside the ten-step chain.
    for class_type, introduction in enumerate(introductions):
        class_name = ("Titan", "Hunter", "Warlock")[class_type]
        legend = next(chain for chain in chains if chain["name"] == f"Legend of the {class_name}" and len(chain["steps"]) == 10)
        predecessor = introduction["steps"][1]
        scalar = scalars[legend["scalar"]]
        policy_id = f"class-introduction-legend-{class_name.lower()}"
        result["acquisitions"].append(dict(id=policy_id, questHash=legend["hash"],
            startKind=legend["steps"][0]["kind"], definitionVersion=VERSION,
            eligibility=dict(class_=class_type, completedSteps=[predecessor["hash"]]),
            nativeValues=[dict(runtimeID=scalar["runtimeID"], sourceSlot=scalar["sourceSlot"], value=100)],
            reacquire="never", sources=introduction["sources"] + [
                "captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/tutorial-cache-hardware-receipt.json",
                "https://www.destinypedia.com/A_Warlock_Rises"]))
        result["acquisitions"][-1]["eligibility"]["class"] = result["acquisitions"][-1]["eligibility"].pop("class_")
        by_kind[predecessor["kind"]].setdefault("acquisitions", []).append(policy_id)
        # Bungie hotfix2.0.0.4 explicitly fixes the case where level40 was
        # reached before the level30 turn-in. The two-step definition follows
        # this full Legend chain; it is not an unrelated parallel grant.
        legend40 = next(chain for chain in chains if chain["name"] == f"Legend of the {class_name}" and len(chain["steps"]) == 2)
        scalar40 = scalars[legend40["scalar"]]
        policy40 = f"class-legend-level40-{class_name.lower()}"
        result["acquisitions"].append(dict(id=policy40, questHash=legend40["hash"],
            startKind=legend40["steps"][0]["kind"], definitionVersion=VERSION,
            eligibility={"class": class_type, "completedQuests": [legend["hash"]]},
            nativeValues=[dict(runtimeID=scalar40["runtimeID"], sourceSlot=scalar40["sourceSlot"], value=100)],
            reacquire="never", sources=legend40["sources"] + [
                "https://www.bungie.net/sr/Forums/Post/153816311",
                "captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/legend-acquisition-contract.json"]))
        by_kind[legend["steps"][-1]["kind"]].setdefault("acquisitions", []).append(policy40)
    taken_king = by_name["The Taken King"]
    scalar = scalars[taken_king["scalar"]]
    result["acquisitions"].append(dict(id="activity-start-coming-war", questHash=taken_king["hash"],
        startKind=taken_king["steps"][0]["kind"], definitionVersion=VERSION,
        activityBindings=[dict(kind="coming-war", activityHash=0x8c78c021)],
        eligibility=dict(progressions=[dict(hash=1716568313, minRank=25)]),
        nativeValues=[dict(runtimeID=scalar["runtimeID"], sourceSlot=scalar["sourceSlot"], value=100)],
        reacquire="never", sources=taken_king["sources"] + ["https://destiny.fandom.com/wiki/The_Taken_King_(Quest)"]))
    for source in purchase_bindings["purchases"]:
        vendor = vendors[source["vendorIndex"]]
        sale = vendor["sales"][source["saleIndex"]]
        if (sale["itemHash"], sale["rawKind"], sale["quantity"]) != (source["itemHash"], source["rawKind"], source["quantity"]):
            raise ValueError("quest purchase source item/quantity mismatch")
        requirements = [native_json_keys(eligibility(condition_tree(prerequisite["condition"]),
            flags, scalars, computed, predicates)) for prerequisite in sale["prerequisites"]]
        if not sale["costs"] or not requirements:
            raise ValueError("quest purchase must retain its price and native prerequisites")
        result["purchases"].append(dict(id=source["id"], vendorIndex=source["vendorIndex"],
            saleIndex=source["saleIndex"], definitionVersion=VERSION, eligibility=dict(allOf=requirements),
            item=dict(hash=sale["itemHash"], rawKind=sale["rawKind"], quantity=sale["quantity"],
                itemLevel=sale["itemLevel"], costs=sale["costs"]),
            objectives=source["objectives"], sources=source["sources"]))
    for source in condition_acquisitions["acquisitions"] + combat_acquisitions["acquisitions"]:
        chain = next(chain for chain in chains if chain["hash"] == source["questHash"])
        if source["startKind"] != chain["steps"][0]["kind"] or not (source.get("conditionTriggered") or source.get("combatBindings")):
            raise ValueError("factual acquisition does not start its declared chain")
        scalar = scalars[chain["scalar"]]
        policy = copy.deepcopy(source)
        policy["definitionVersion"] = VERSION
        policy["nativeValues"] = [dict(runtimeID=scalar["runtimeID"], sourceSlot=scalar["sourceSlot"], value=100)]
        result["acquisitions"].append(policy)
    for source in loot_bindings["lootDrops"]:
        policy = copy.deepcopy(source)
        policy["definitionVersion"] = VERSION
        result["lootDrops"].append(policy)
    for status in coverage["chains"]:
        policies = [policy for policy in result["acquisitions"] if policy["questHash"] == status["questHash"]]
        status["acquisitionPolicies"] = [policy["id"] for policy in policies]
        if policies and status["acquisition"].startswith("unresolved"):
            status["acquisition"] = "declared-server-event-policy"
        if status["name"] in ("A Hunter Rises", "A Titan Rises", "A Warlock Rises"):
            status["acquisition"] = "existing-character-creation-starter"
        status["priority"] = "campaign" if status["name"] in {
            "A Hunter Rises", "A Titan Rises", "A Warlock Rises", "Nothing Left but the Fall",
            "Against the Hive", "Fruit of the Garden", "The Dark Below", "House of Wolves",
            "The Taken King"} else "class-progression" if status["name"].startswith(("Legend of", "Path of")) else "side-branch"
    return result, coverage


def compile_objective_events(base_events, activities, vendor_catalog, base_events_path):
    """Join reviewed event contracts, retaining exact native visit tuples.

    Patrol/kill/ability proposals without a qualified delivery hook are not
    emitted. Activity rows identify registered server producers explicitly.
    """
    event_names = {"bounty_claim": "bounty-claimed", "character_level": "character-level",
                   "tutorial_item_equip": "item-equipped", "native_vendor_action": "vendor-visited"}
    vendors = {vendor["vendorIndex"]: vendor for vendor in vendor_catalog["vendors"]}
    bindings = []
    for row in base_events["Bindings"] + base_events["NativeVendorVisitBindings"]:
        binding = dict(rawKind=row["RawKind"], objectiveHash=row["ObjectiveHash"],
            eventKind=event_names[row["EventKind"]], threshold=row["Threshold"],
            priorStepHash=row["PriorStepHash"], vendorIndex=row["VendorIndex"],
            sources=[base_events_path, row["SourceURL"]])
        if row["EventKind"] == "native_vendor_action":
            vendor = vendors[row["VendorIndex"]]
            event = vendor["events"][row["EventIndex"]]
            action = event["actions"][row["ActionIndex"]]
            if row["SaleIndex"] not in event["saleIndices"]:
                raise ValueError("native visit binding has no matching source sale")
            binding["vendorBindings"] = [dict(vendorIndex=row["VendorIndex"],
                eventIndex=row["EventIndex"], actionIndex=row["ActionIndex"], saleIndex=row["SaleIndex"],
                choiceHash=0, completionFlag=action["completionFlag"], packageTag=vendor["packageTag"],
                packageSHA256=vendor["packageSHA256"])]
        bindings.append(binding)
    bindings.extend(copy.deepcopy(activities["bindings"]))
    identities = set()
    for binding in bindings:
        identity = (binding["rawKind"], binding["objectiveHash"], binding["eventKind"],
                    binding.get("activityKind"), binding.get("activityHash"))
        if identity in identities:
            raise ValueError(f"duplicate quest objective event binding {identity}")
        identities.add(identity)
    return dict(version=1, bindings=bindings)


def existing_credit_inventory(path):
    """Inventory literal named bindings; this is not a runtime Go parser.

    The authoritative normal server still uses its typed Go getter. Refuse
    changed declaration shapes instead of silently inventing a source hook.
    """
    credits = []
    for match in re.finditer(r'case "([^"]+)":(.*?)(?=\n\tcase |\n\tdefault:)', path.read_text(), re.S):
        body = match[2]
        kind = re.search(r'\bRawKind:\s*(\d+)', body)
        objectives = re.search(r'\bObjectives:\s*\[\]uint32\{([^}]+)\}', body)
        if not kind or not objectives:
            raise ValueError(f"unsupported literal quest credit declaration {match[1]}")
        credits.append(dict(name=match[1], rawKind=int(kind[1]),
            objectives=[int(value.strip(), 0) for value in objectives[1].split(',') if value.strip()],
            source=str(path.relative_to(ROOT) if path.is_absolute() else path)))
    if not credits:
        raise ValueError("existing quest credit inventory is empty")
    return credits


def annotate_runtime_sources(coverage, events, credits, purchases, loot_drops):
    for chain in coverage["chains"]:
        for step in chain["steps"]:
            step["objectiveEvents"] = [binding for binding in events if binding["rawKind"] == step["rawKind"]]
            step["ownedCommandCredits"] = [credit for credit in credits if credit["rawKind"] == step["rawKind"]]
            step["purchases"] = [policy["id"] for policy in purchases
                if any(objective["rawKind"] == step["rawKind"] for objective in policy["objectives"])]
            step["lootPickups"] = [policy["id"] for policy in loot_drops if policy["rawKind"] == step["rawKind"]]
            step["runtimeSource"] = "native-0388-action" if step["status"] == "native-vendor-transition" else (
                "declared-factual-producer" if step["objectiveEvents"] or step["ownedCommandCredits"] or step["purchases"] or step["lootPickups"]
                else "objective-producer-not-qualified")


def compile_talent_upgrades(fixture):
    policies = []
    for grid in fixture["grids"]:
        decoded, _ = decode_grid(grid)
        policies.extend(decoded)
    policies.sort(key=lambda policy: (policy["gridHash"], policy["nodeIndex"]))
    return dict(version=1, policies=policies)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", type=Path, required=True)
    parser.add_argument("--taken", type=Path, required=True)
    parser.add_argument("--vendors", type=Path, required=True)
    parser.add_argument("--sources", type=Path, default=ROOT / "v2/internal/investment/quest_native_sources.json")
    parser.add_argument("--rewards", type=Path, default=ROOT / "v2/internal/investment/reward_policies.json")
    parser.add_argument("--progression-flags", type=Path, default=ROOT / "v2/internal/investment/quest_progression_flags.json")
    parser.add_argument("--progressions", type=Path, default=ROOT / "v2/internal/investment/import_progressions.json")
    parser.add_argument("--sale-recipes", type=Path, default=ROOT / "tools/data/quest_sale_recipes.json")
    parser.add_argument("--flag-predicates", type=Path, default=ROOT / "tools/data/quest_flag_predicates.json")
    parser.add_argument("--purchase-bindings", type=Path, default=ROOT / "tools/data/quest_purchase_bindings.json")
    parser.add_argument("--condition-acquisitions", type=Path, default=ROOT / "tools/data/quest_condition_acquisitions.json")
    parser.add_argument("--combat-acquisitions", type=Path, default=ROOT / "tools/data/quest_combat_acquisitions.json")
    parser.add_argument("--loot-bindings", type=Path, default=ROOT / "tools/data/quest_loot_bindings.json")
    parser.add_argument("--existing-credits", type=Path, default=ROOT / "v2/internal/investment/strike_quest_policy.go")
    parser.add_argument("--talent-contract", type=Path, default=ROOT / "captures/ps3/analysis/20261014-talent-upgrade-prerequisite-correction/source-contract.json")
    parser.add_argument("--talent-sources", type=Path, default=ROOT / "v2/internal/investment/testdata/talent_activation_sources.json")
    parser.add_argument("--talent-output", type=Path, default=ROOT / "v2/internal/investment/talent_node_upgrades.json")
    parser.add_argument("--base-events", type=Path, default=ROOT / "captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/generic-event-bindings.json")
    parser.add_argument("--activity-bindings", type=Path, default=ROOT / "tools/data/quest_activity_bindings.json")
    parser.add_argument("--events-output", type=Path, default=ROOT / "v2/internal/investment/quest_objective_events.json")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--coverage", type=Path, required=True)
    args = parser.parse_args()
    def read(path):
        data = gzip.decompress(path.read_bytes()) if path.suffix == ".gz" else path.read_bytes()
        return json.loads(data)
    result, coverage = compile_catalog(normalize(read(args.base), read(args.taken)),
        read(args.vendors), read(args.sources), read(args.rewards), read(args.progression_flags),
        read(args.progressions), read(args.sale_recipes), read(args.flag_predicates), read(args.purchase_bindings),
        read(args.condition_acquisitions), read(args.combat_acquisitions), read(args.loot_bindings))
    events = compile_objective_events(read(args.base_events), read(args.activity_bindings),
        read(args.vendors), str(args.base_events.relative_to(ROOT) if args.base_events.is_absolute() else args.base_events))
    talent_sources = str(args.talent_sources.relative_to(ROOT) if args.talent_sources.is_absolute() else args.talent_sources)
    if read(args.talent_contract)["inputs"].get(talent_sources) != hashlib.sha256(args.talent_sources.read_bytes()).hexdigest():
        raise ValueError("talent source fixture does not match its qualified contract")
    talents = compile_talent_upgrades(read(args.talent_sources))
    coverage["talentUpgrades"] = talents["policies"]
    coverage["objectiveEvents"] = events["bindings"]
    coverage["classification"] = read(args.taken)["classification"]
    coverage["purchases"] = result["purchases"]
    coverage["predicateSources"] = read(args.flag_predicates)["flags"]
    credits = existing_credit_inventory(args.existing_credits)
    coverage["existingOwnedCredits"] = credits
    annotate_runtime_sources(coverage, events["bindings"], credits, result["purchases"], result["lootDrops"])
    coverage["lootDrops"] = result["lootDrops"]
    coverage["summary"] = dict(researchedParents=len(coverage["classification"]),
        researchedSteps=sum(row["stepCount"] for row in coverage["classification"]),
        compiledParents=len(result["chains"]), compiledSteps=sum(len(chain["steps"]) for chain in result["chains"]),
        nativeTurnInSteps=sum(row["trigger"] == "vendor" for row in result["transitions"]),
        automaticSteps=sum(row["trigger"] == "automatic" for row in result["transitions"]),
        acquisitionPolicies=len(result["acquisitions"]),
        acquisitionPoliciesWithUnknownPredicates=sum(bool(unresolved_flags(row["eligibility"])) for row in result["acquisitions"]),
        initialClassStarterParents=3, objectiveEventBindings=len(events["bindings"]),
        purchasePolicies=len(result["purchases"]),
        stepsWithoutQualifiedObjectiveProducer=sum(step["runtimeSource"] == "objective-producer-not-qualified"
            for chain in coverage["chains"] for step in chain["steps"]))
    coverage["inputs"] = [dict(path=str(path.relative_to(ROOT) if path.is_absolute() else path),
        sha256=hashlib.sha256(path.read_bytes()).hexdigest()) for path in (
            args.base, args.taken, args.vendors, args.sources, args.rewards,
            args.progression_flags, args.progressions, args.sale_recipes, args.flag_predicates,
            args.purchase_bindings, args.condition_acquisitions, args.combat_acquisitions, args.loot_bindings,
            args.base_events, args.activity_bindings, args.existing_credits, args.talent_contract, args.talent_sources)]
    for path, value in ((args.output, result), (args.coverage, coverage), (args.events_output, events), (args.talent_output, talents)):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(value, indent=2)+"\n")
    print(json.dumps({**{key: len(result[key]) for key in ("chains", "transitions", "acquisitions")},
        "objectiveEvents": len(events["bindings"])}))


if __name__ == "__main__":
    main()
