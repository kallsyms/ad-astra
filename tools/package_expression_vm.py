"""Decode PS3 1.24 float4 expressions without executing diagnostic text.

Instruction boundaries come from 00266470 / dispatch table 012e2fb0. This is
an analysis IR, not a bit-exact replacement for the PPU's vector arithmetic.
Unknown arithmetic remains explicit; it must not become a guessed constant.
"""
import math
import struct

import package_sensor_catalog as package


# The aliases really share native handlers (05/03 and 06/01).
OPERATIONS = {
    0x00: ("end", 0),
    0x01: ("add", 2), 0x02: ("subtract", 2), 0x03: ("multiply", 2),
    0x04: ("divide", 2), 0x05: ("multiply", 2), 0x06: ("add", 2),
    0x08: ("minimum", 2), 0x09: ("maximum", 2), 0x0b: ("dot4", 2),
    0x0c: ("join_x_yzw", 2), 0x0d: ("join_xy_zw", 2),
    0x0e: ("join_xyz_w", 2), 0x0f: ("cubic_polynomial", 2),
    0x12: ("multiply_add", 3), 0x15: ("absolute", 1), 0x17: ("floor", 1),
    0x1a: ("fraction", 1), 0x1b: ("normalize4", 1),
    0x1c: ("normalize3", 1), 0x1d: ("negate", 1), 0x21: ("splat_x", 1),
    0x22: ("swizzle", 1), 0x23: ("saturate", 1),
    0x26: ("length4", 1),
    0x34: ("constant", 0), 0x35: ("constant_lerp", 1),
    0x36: ("constant_lerp_saturate", 1),
    0x37: ("piecewise_cubic4", 1),
    0x3c: ("input_a", 0), 0x3d: ("input_b", 0), 0x3e: ("store", 1),
}
IMMEDIATE_OPS = {0x22, *range(0x34, 0x3f)}


def decode(code):
    """Retain every instruction, including unknowns, and reject bad framing."""
    instructions = []
    pc = 0
    while pc < len(code):
        offset, opcode = pc, code[pc]
        pc += 1
        if opcode > 0x3e:
            raise ValueError(f"invalid expression opcode {opcode:#x} at {offset:#x}")
        name, _ = OPERATIONS.get(opcode, (f"unknown_{opcode:02x}", None))
        row = dict(offset=offset, opcode=opcode, operation=name)
        if opcode in IMMEDIATE_OPS:
            if pc == len(code):
                raise ValueError("truncated expression operand")
            row["operand"] = code[pc]
            pc += 1
        if opcode not in OPERATIONS:
            row["unresolved"] = True
        instructions.append(row)
        if opcode == 0:
            # The interpreter exits; trailing storage is not executable code.
            if pc != len(code):
                row["unreachable_bytes"] = code[pc:].hex()
            break
    return instructions


def symbolic(instructions, constants):
    """Produce ordered output expressions; never continue through an unknown op."""
    stack, stores = [], []
    for instruction in instructions:
        opcode = instruction["opcode"]
        if opcode == 0:
            break
        if opcode not in OPERATIONS:
            return dict(unresolved=True, stopped_at=instruction["offset"], stores=stores)
        name, arity = OPERATIONS[opcode]
        if len(stack) < arity:
            raise ValueError(f"expression stack underflow at {instruction['offset']:#x}")
        args = stack[-arity:] if arity else []
        if arity:
            del stack[-arity:]
        operand = instruction.get("operand")
        if opcode == 0x3e:
            stores.append(dict(output=operand, value=args[0]))
            continue
        node = dict(operation=name)
        if opcode == 0x34:
            if operand >= len(constants):
                raise ValueError("expression constant index outside pool")
            node["value"] = constants[operand]
        elif opcode in (0x35, 0x36):
            if operand + 1 >= len(constants):
                raise ValueError("expression constant pair outside pool")
            node.update(start=constants[operand], end=constants[operand + 1])
        elif opcode == 0x37:
            # 00265a04: four coefficient vectors and four interval starts.
            # A lane mask selects the last interval whose start is <= input.
            if operand + 4 >= len(constants):
                raise ValueError("expression cubic table outside pool")
            node["coefficients"] = constants[operand:operand + 4]
            node["interval_starts"] = constants[operand + 4]
        elif opcode in (0x3c, 0x3d):
            node["index"] = operand
        elif opcode == 0x22:
            # 010a7810 rotates by 4,6,0,2, then masks 0x0c. The immediate
            # 00/55/aa/ff splats x/y/z/w; 1b is identity.
            node["lanes"] = [(operand >> (6 - 2 * lane)) & 3 for lane in range(4)]
        if args:
            node["arguments"] = args
        stack.append(node)
        if len(stack) > 256:
            raise ValueError("expression stack exceeds analysis bound")
    return dict(unresolved=False, stores=stores, remaining_stack=stack)


def expression(blob, offset):
    code = bytes(blob[p] for p in package.array(blob, offset, 0x80800009, 1))
    constants = [list(struct.unpack_from(">4f", blob, p))
                 for p in package.array(blob, offset + 8, 0x80800090, 16)]
    native = package.word(blob, offset + 0x1c)
    instructions = decode(code)
    result = dict(offset=offset, bytecode=code.hex(), constants=constants,
                  native_evaluator_index=native, instructions=instructions,
                  unknown_10=package.word(blob, offset + 0x10),
                  unknown_14=package.word(blob, offset + 0x14),
                  unknown_18=package.word(blob, offset + 0x18))
    if native:
        result["analysis"] = dict(unresolved=True, reason="native_evaluator")
    elif not code:
        result["analysis"] = dict(unresolved=False, stores=[], writes_nothing=True)
    else:
        result["analysis"] = symbolic(instructions, constants)
    return result


def component(blob, root):
    channels = []
    for index, row in enumerate(package.array(blob, root + 0x70, 0x80800883, 64)):
        channels.append(dict(index=index, name_hash=f"{package.word(blob, row):08x}",
                             expression=expression(blob, row + 4),
                             input_indices=[struct.unpack_from(">h", blob, p)[0]
                                            for p in package.array(blob, row + 0x24,
                                                                   0x80800007, 2)],
                             writable_slot=struct.unpack_from(">h", blob, row + 0x2c)[0],
                             unknown_2e=struct.unpack_from(">H", blob, row + 0x2e)[0]))

    def named_channels(field, writable):
        result, names = [], set()
        for row in package.array(blob, root + field, 0x8080087b, 12):
            scope, name, index = struct.unpack_from(">III", blob, row)
            if index >= len(channels):
                raise ValueError("named expression channel outside channel table")
            identity = (scope, name)
            if identity in names:
                raise ValueError("duplicate scoped expression channel name")
            names.add(identity)
            if writable and channels[index]["writable_slot"] < 0:
                raise ValueError("writable expression name resolves to a read-only channel")
            result.append(dict(scope_hash=f"{scope:08x}", name_hash=f"{name:08x}",
                               channel_index=index))
        return result

    # Native001fdbe8 searches the writable index;001fe344 writes the selected
    # channel's retained float4 slot and marks it dirty. Getter names are a
    # separate index. A named getter does not grant write access to its input.
    return dict(channels=channels, writable_names=named_channels(0x88, True),
                native_input_names=named_channels(0x90, False))


def contextual_expression(blob, offset):
    """00c0be88: up to eight named float4 inputs, selected by actor context.

    Empty/missing actor contexts leave a zero-initialized input. The caller,
    not the VM, supplies current targets and the two context actors.
    """
    inputs = []
    for row in package.array(blob, offset, 0x80800682, 8):
        inputs.append(dict(name_hash=f"{package.word(blob, row):08x}",
                           actor_context=blob[row + 4],
                           unknown_05=blob[row + 5:row + 8].hex()))
    if len(inputs) > 8:
        raise ValueError("contextual expression exceeds eight native inputs")
    return dict(inputs=inputs, program=expression(blob, offset + 8))


def evaluate(node, inputs_a=(), inputs_b=()):
    """Mathematical preview for finite input vectors, not native rounding parity.

    This is deliberately an interpreter of the decoded IR only. Diagnostic
    strings are never executable. Unsupported operations fail explicitly.
    """
    operation = node["operation"]
    args = [evaluate(arg, inputs_a, inputs_b) for arg in node.get("arguments", [])]
    if operation == "constant":
        result = node["value"]
    elif operation in ("input_a", "input_b"):
        bank = inputs_a if operation == "input_a" else inputs_b
        if node["index"] >= len(bank):
            raise ValueError("missing expression input vector")
        result = bank[node["index"]]
    elif operation == "swizzle":
        result = [args[0][lane] for lane in node["lanes"]]
    elif operation == "splat_x":
        result = [args[0][0]] * 4
    elif operation.startswith("join_"):
        count = {"join_x_yzw": 1, "join_xy_zw": 2, "join_xyz_w": 3}[operation]
        result = args[0][:count] + args[1][:4 - count]
    elif operation == "dot4":
        result = [sum(a * b for a, b in zip(*args))] * 4
    elif operation == "length4":
        result = [math.sqrt(sum(value * value for value in args[0]))] * 4
    elif operation in ("normalize3", "normalize4"):
        count = 3 if operation == "normalize3" else 4
        length = math.sqrt(sum(value * value for value in args[0][:count]))
        result = [value / length if length else 0 for value in args[0]]
    elif operation == "cubic_polynomial":
        a, b, c, d = args[1]
        result = [(a * x + b) * x * x + c * x + d for x in args[0]]
    elif operation in ("constant_lerp", "constant_lerp_saturate"):
        result = [start + (end - start) * value
                  for start, end, value in zip(node["start"], node["end"], args[0])]
        if operation == "constant_lerp_saturate":
            result = [min(1, max(0, value)) for value in result]
    elif operation == "piecewise_cubic4":
        # Authored users splat the scalar before calling this helper. Each
        # lane evaluates its own cubic; the comparison mask chooses a lane.
        a, b, c, d = node["coefficients"]
        admitted = [value >= start for value, start in zip(args[0], node["interval_starts"])]
        selected = [admitted[i] != (admitted[i + 1] if i < 3 else False) for i in range(4)]
        value = sum(((a[i] * x + b[i]) * x * x + c[i] * x + d[i])
                    for i, x in enumerate(args[0]) if selected[i])
        result = [value] * 4
    else:
        functions = {
            "add": lambda a, b: a + b,
            "subtract": lambda a, b: a - b,
            "multiply": lambda a, b: a * b,
            "divide": lambda a, b: a / b,
            "minimum": min, "maximum": max,
            "multiply_add": lambda a, b, c: a * b + c,
            "negate": lambda a: -a, "absolute": abs, "floor": math.floor,
            "fraction": lambda a: a - math.floor(a),
            "saturate": lambda a: min(1, max(0, a)),
        }
        if operation not in functions:
            raise ValueError(f"unsupported expression operation: {operation}")
        result = [functions[operation](*lane) for lane in zip(*args)]
    if len(result) != 4 or not all(math.isfinite(value) for value in result):
        raise ValueError("expression preview requires finite float4 values")
    return list(result)
