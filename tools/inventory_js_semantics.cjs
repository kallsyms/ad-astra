#!/usr/bin/env node
"use strict";

// Refine the exhaustive lexical census with real Acorn syntax trees. This
// inventories source bindings; it does not infer runtime types or visual proof.
const fs = require("fs");
const path = require("path");
const crypto = require("crypto");
const readline = require("readline");
const acorn = require("acorn");

function digest(value) {
    return crypto.createHash("sha256").update(value).digest("hex");
}

function argumentsFrom(argv) {
    const values = {};
    for (let index = 0; index < argv.length; index += 2) {
        const key = argv[index];
        if (!key.startsWith("--") || argv[index + 1] === undefined) {
            throw new Error("expected --name value arguments");
        }
        values[key.slice(2)] = argv[index + 1];
    }
    for (const key of ["source-root", "lexical-census", "output-dir"]) {
        if (!values[key]) throw new Error(`missing --${key}`);
    }
    return values;
}

function collectFiles(root, relative) {
    const result = [];
    const target = path.join(root, relative);
    if (!fs.existsSync(target)) return result;
    for (const entry of fs.readdirSync(target, { withFileTypes: true })) {
        const child = path.posix.join(relative, entry.name);
        if (entry.isDirectory()) result.push(...collectFiles(root, child));
        else if (/\.(?:js|mjs|cjs|jsx)$/.test(entry.name)) result.push(child);
    }
    return result.sort();
}

function tokenKey(file, line, column) {
    return `${file}:${line}:${column}`;
}

async function lexicalIndex(census, files) {
    const index = new Map();
    const filesWithTokens = new Set();
    const scoped = new Set(files);
    const stream = readline.createInterface({ input: fs.createReadStream(census), crlfDelay: Infinity });
    for await (const line of stream) {
        const row = JSON.parse(line);
        if (!scoped.has(row.location.file) || row.language !== "javascript") continue;
        filesWithTokens.add(row.location.file);
        const key = tokenKey(row.location.file, row.location.line, row.location.column);
        const existing = index.get(key) || [];
        existing.push(row.id);
        index.set(key, existing);
    }
    return { tokens: index, filesWithTokens };
}

function literal(node) {
    if (!node) return { known: false };
    if (node.type === "Literal") {
        if (node.regex) return { known: true, value: { regexp: node.raw } };
        return { known: true, value: typeof node.value === "bigint" ? { bigint: String(node.value) } : node.value };
    }
    if (node.type === "UnaryExpression" && ["-", "+"].includes(node.operator)) {
        const child = literal(node.argument);
        if (child.known && typeof child.value === "number") {
            return { known: true, value: node.operator === "-" ? -child.value : child.value };
        }
    }
    return { known: false };
}

function keyName(node, computed) {
    if (!computed && node.type === "Identifier") return { name: node.name, dynamic: false };
    const value = literal(node);
    if (value.known && ["string", "number"].includes(typeof value.value)) {
        return { name: String(value.value), dynamic: false };
    }
    return { name: "{dynamic}", dynamic: true };
}

function expression(node, source) {
    if (!node) return "{absent}";
    if (node.type === "Identifier") return node.name;
    if (node.type === "ThisExpression") return "this";
    if (node.type === "ChainExpression") return expression(node.expression, source);
    if (node.type === "MemberExpression") {
        const key = keyName(node.property, node.computed);
        return `${expression(node.object, source)}.${key.name}`;
    }
    const value = literal(node);
    if (value.known) return JSON.stringify(value.value);
    return `{${node.type}@${node.loc.start.line}:${node.loc.start.column + 1}}`;
}

function parentIndex(root) {
    const parents = new Map();
    function walk(node) {
        for (const [name, value] of Object.entries(node)) {
            if (["loc", "start", "end"].includes(name)) continue;
            const children = Array.isArray(value) ? value : [value];
            for (const child of children) {
                if (child && typeof child === "object" && typeof child.type === "string") {
                    parents.set(child, node);
                    walk(child);
                }
            }
        }
    }
    walk(root);
    return parents;
}

function enclosing(node, parents, predicate) {
    let current = node;
    while (current) {
        if (predicate(current)) return current;
        current = parents.get(current);
    }
    return null;
}

function functionScope(node, parents) {
    const scope = enclosing(node, parents, value => /Function/.test(value.type));
    if (!scope) return "{top-level}";
    if (scope.id) return scope.id.name;
    const parent = parents.get(scope);
    if (parent && parent.type === "VariableDeclarator" && parent.id.type === "Identifier") return parent.id.name;
    if (parent && parent.type === "Property") return keyName(parent.key, parent.computed).name;
    return `{function@${scope.loc.start.line}:${scope.loc.start.column + 1}}`;
}

function objectOwner(node, parents, source, depth = 0) {
    if (depth > 20) return "{ownership-depth-limit}";
    const parent = parents.get(node);
    if (!parent) return "{root-object}";
    if (parent.type === "VariableDeclarator") {
        return node === parent.init ? expression(parent.id, source) : `{destructure:${expression(parent.init, source)}}`;
    }
    if (parent.type === "AssignmentExpression") return expression(parent.left, source);
    if (parent.type === "Property") {
        return `${objectOwner(parents.get(parent), parents, source, depth + 1)}.${keyName(parent.key, parent.computed).name}`;
    }
    if (parent.type === "ArrayExpression") return `${objectOwner(parent, parents, source, depth + 1)}.[]`;
    if (parent.type === "CallExpression" || parent.type === "NewExpression") {
        const argument = parent.arguments.indexOf(node);
        const first = literal(parent.arguments[0]);
        const selector = first.known ? `,selector=${JSON.stringify(first.value)}` : "";
        return `${expression(parent.callee, source)}(arg${argument}${selector})`;
    }
    if (parent.type === "ReturnStatement") return `${functionScope(parent, parents)}.return`;
    return `{object@${node.loc.start.line}:${node.loc.start.column + 1}}`;
}

function callbackContext(node, parents, source) {
    const fn = enclosing(node, parents, value => /Function/.test(value.type));
    const caller = fn && parents.get(fn);
    if (!caller || caller.type !== "CallExpression") return null;
    const event = literal(caller.arguments[0]);
    return { callee: expression(caller.callee, source), selector: event.known ? event.value : "{dynamic}" };
}

function extract(file, source, tokens, originalFilePresent) {
    let tree;
    let sourceType = file.endsWith(".mjs") ? "module" : "script";
    try {
        tree = acorn.parse(source, { ecmaVersion: "latest", sourceType, locations: true, allowHashBang: true });
    } catch (error) {
        if (sourceType === "module") throw error;
        sourceType = "module";
        tree = acorn.parse(source, { ecmaVersion: "latest", sourceType, locations: true, allowHashBang: true });
    }
    const parents = parentIndex(tree);
    const rows = [];
    function emit(kind, node, details, tokenNode = node) {
        const location = { file, line: node.loc.start.line, column: node.loc.start.column + 1,
            end_line: node.loc.end.line, end_column: node.loc.end.column + 1 };
        const tokenLocation = tokenNode.type === "UnaryExpression" ? tokenNode.argument.loc.start : tokenNode.loc.start;
        const key = tokenKey(file, tokenLocation.line, tokenLocation.column + 1);
        let lexicalIDs = tokens.get(key) || [];
        let joinKind = lexicalIDs.length ? (tokenNode.type === "UnaryExpression" ? "unary_operand" : "exact_token") :
            (originalFilePresent ? "missing" : "file_not_in_original_lexical_scope");
        // The original lexical census retains a template as one whole token.
        // Acorn additionally parses its interpolated expressions. Keep their
        // exact syntax IDs and explicitly link to that enclosing source token.
        if (!lexicalIDs.length) {
            let parent = parents.get(tokenNode);
            while (parent) {
                if (parent.type === "TemplateLiteral") {
                    const templateKey = tokenKey(file, parent.loc.start.line, parent.loc.start.column + 1);
                    if (tokens.has(templateKey)) {
                        lexicalIDs = tokens.get(templateKey);
                        joinKind = "enclosing_template_token";
                        break;
                    }
                }
                parent = parents.get(parent);
            }
        }
        if (!lexicalIDs.length && details.dynamic && tokenNode.type !== "TemplateLiteral") {
            const descendants = [...parents.keys()].filter(child => child.start >= tokenNode.start && child.end <= tokenNode.end)
                .sort((left, right) => left.start - right.start);
            for (const child of descendants) {
                const childKey = tokenKey(file, child.loc.start.line, child.loc.start.column + 1);
                if (tokens.has(childKey)) {
                    lexicalIDs = tokens.get(childKey);
                    joinKind = "computed_expression_anchor";
                    break;
                }
            }
        }
        const id = `jsa_${digest(JSON.stringify([file, kind, node.start, node.end, details.binding || details.name || ""])).slice(0, 24)}`;
        rows.push({ id, language: "javascript", parser: "acorn", kind, location,
            lexical_ids: lexicalIDs, lexical_join_kind: joinKind, function_scope: functionScope(node, parents),
            callback: callbackContext(node, parents, source), expression: source.slice(node.start, node.end),
            status: "source_binding_unreviewed_no_visual_claim", ...details });
    }
    function domain(kind, holder, valueNode, binding, extra = {}) {
        const value = literal(valueNode);
        if (value.known) emit(kind, valueNode, { binding, value: value.value, ...extra });
    }
    for (const node of [tree, ...parents.keys()]) {
        if (node.type === "MemberExpression") {
            const property = keyName(node.property, node.computed);
            const parent = parents.get(node);
            let access = "read";
            if (parent && parent.type === "AssignmentExpression" && parent.left === node) access = parent.operator === "=" ? "write" : "read_write";
            if (parent && parent.type === "UpdateExpression") access = "read_write";
            if (parent && parent.type === "CallExpression" && parent.callee === node) access = "call";
            emit("member_property", node, { name: property.name, binding: expression(node, source),
                object: expression(node.object, source), computed: node.computed, dynamic: property.dynamic,
                dynamic_expression: property.dynamic ? source.slice(node.property.start, node.property.end) : null, access }, node.property);
        } else if (["Property", "PropertyDefinition", "MethodDefinition"].includes(node.type)) {
            const property = keyName(node.key, node.computed);
            const classNode = node.type === "Property" ? null : enclosing(node, parents, value => /Class(?:Declaration|Expression)/.test(value.type));
            const owner = classNode ? (classNode.id ? classNode.id.name : `{class@${classNode.loc.start.line}}`) : objectOwner(parents.get(node), parents, source);
            const binding = `${owner}.${property.name}`;
            emit("object_property", node, { name: property.name, binding, object: owner,
                dynamic: property.dynamic, dynamic_expression: property.dynamic ? source.slice(node.key.start, node.key.end) : null,
                method: Boolean(node.method || node.value && /Function/.test(node.value.type)), shorthand: Boolean(node.shorthand),
                value_type: node.value ? node.value.type : "{absent}" }, node.key);
            domain("property_literal", node, node.value, binding);
        } else if (node.type === "AssignmentExpression") {
            domain("assignment_literal", node, node.right, expression(node.left, source), { operator: node.operator });
        } else if (node.type === "VariableDeclarator") {
            const declaration = parents.get(node);
            domain("binding_literal", node, node.init, expression(node.id, source), { declaration_kind: declaration.kind });
        } else if (node.type === "BinaryExpression" && ["===", "!==", "==", "!=", "<", ">", "<=", ">="].includes(node.operator)) {
            if (literal(node.right).known) domain("comparison_literal", node, node.right, expression(node.left, source), { operator: node.operator, literal_side: "right" });
            if (literal(node.left).known) domain("comparison_literal", node, node.left, expression(node.right, source), { operator: node.operator, literal_side: "left" });
        } else if (node.type === "SwitchCase" && node.test) {
            const statement = enclosing(parents.get(node), parents, value => value.type === "SwitchStatement");
            domain("switch_literal", node, node.test, expression(statement.discriminant, source));
        } else if (node.type === "CallExpression") {
            node.arguments.forEach((argument, index) => domain("call_argument_literal", node, argument,
                `${expression(node.callee, source)}.arg${index}`, { argument_index: index }));
        } else if (node.type === "TemplateLiteral" && node.expressions.length) {
            emit("dynamic_template", node, { binding: `{template@${node.loc.start.line}:${node.loc.start.column + 1}}`, dynamic: true,
                dynamic_expression: source.slice(node.start, node.end) });
        }
    }
    return { rows, sourceType };
}

async function main() {
    const args = argumentsFrom(process.argv.slice(2));
    const root = path.resolve(args["source-root"]);
    const output = path.resolve(args["output-dir"]);
    const files = [...collectFiles(root, "v2/internal/game/scripts"), ...collectFiles(root, "v2/internal/accountservice/web")];
    const lexical = await lexicalIndex(args["lexical-census"], files);
    const tokens = lexical.tokens;
    fs.mkdirSync(output, { recursive: true });
    const rowsPath = path.join(output, "javascript-acorn-symbols.jsonl");
    const descriptor = fs.openSync(rowsPath, "w");
    const coverage = [];
    const candidates = new Map();
    const counts = {};
    const joinCounts = {};
    let rowCount = 0;
    let missingTokenJoins = 0;
    try {
        for (const file of files) {
            const source = fs.readFileSync(path.join(root, file), "utf8");
            const report = { file, sha256: digest(source), bytes: Buffer.byteLength(source), declarations: 0, error: null,
                original_lexical_file_present: lexical.filesWithTokens.has(file) };
            try {
                const parsed = extract(file, source, tokens, report.original_lexical_file_present);
                report.source_type = parsed.sourceType;
                report.declarations = parsed.rows.length;
                for (const row of parsed.rows) {
                    fs.writeSync(descriptor, JSON.stringify(row) + "\n");
                    rowCount++;
                    counts[row.kind] = (counts[row.kind] || 0) + 1;
                    joinCounts[row.lexical_join_kind] = (joinCounts[row.lexical_join_kind] || 0) + 1;
                    if (!row.lexical_ids.length) missingTokenJoins++;
                    const candidateKey = JSON.stringify([file, row.kind, row.binding]);
                    if (!candidates.has(candidateKey)) {
                        candidates.set(candidateKey, { id: `jsc_${digest(candidateKey).slice(0, 24)}`, file,
                            kind: row.kind, binding: row.binding, name: row.name || null, dynamic: Boolean(row.dynamic),
                            values: [], occurrences: [], status: "named_source_candidate_requires_consumer_review" });
                    }
                    const candidate = candidates.get(candidateKey);
                    if (Object.prototype.hasOwnProperty.call(row, "value") && !candidate.values.some(value => JSON.stringify(value) === JSON.stringify(row.value))) candidate.values.push(row.value);
                    candidate.occurrences.push({ id: row.id, lexical_ids: row.lexical_ids, line: row.location.line,
                        column: row.location.column, function_scope: row.function_scope, callback: row.callback,
                        lexical_join_kind: row.lexical_join_kind,
                        access: row.access || null, dynamic_expression: row.dynamic_expression || null });
                }
            } catch (error) {
                report.error = { message: error.message, line: error.loc && error.loc.line, column: error.loc && error.loc.column + 1 };
            }
            coverage.push(report);
        }
    } finally {
        fs.closeSync(descriptor);
    }
    fs.writeFileSync(path.join(output, "javascript-acorn-candidates.jsonl"), [...candidates.values()].map(row => JSON.stringify(row)).join("\n") + "\n");
    fs.writeFileSync(path.join(output, "javascript-acorn-file-coverage.json"), JSON.stringify(coverage, null, 2) + "\n");
    const summary = { parser: "acorn", parser_version: acorn.version, files: files.length, rows: rowCount,
        candidates: candidates.size, kinds: counts, missing_lexical_token_joins: missingTokenJoins,
        lexical_join_kinds: joinCounts,
        files_not_in_original_lexical_scope: coverage.filter(row => !row.original_lexical_file_present).map(row => row.file),
        errors: coverage.filter(row => row.error),
        limits: ["Syntax and literal binding only; JavaScript runtime type/alias/dataflow is not inferred.",
            "Computed dynamic keys/templates remain explicit unresolved candidates.",
            "Methods, generic operations, object schemas, content selectors and actual visible consumer fields require separate lane classification.",
            "Comparison numbers can be thresholds rather than enums; a literal domain is not automatically a native enumeration.",
            "Lexical IDs join the original complete census; Acorn IDs identify exact richer syntax occurrences."] };
    fs.writeFileSync(path.join(output, "javascript-acorn-summary.json"), JSON.stringify(summary, null, 2) + "\n");
    console.log(JSON.stringify(summary, null, 2));
    if (summary.errors.length) process.exitCode = 1;
}

main().catch(error => { console.error(error.stack); process.exitCode = 1; });
