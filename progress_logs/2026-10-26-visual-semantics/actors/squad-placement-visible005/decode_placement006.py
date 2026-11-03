"""Extend the existing complete native F1 decoder with placement and demand."""

import importlib.util
from pathlib import Path


path = Path(__file__).resolve().parent.parent / "ai-objective-reference003/decode_assignment005.py"
spec = importlib.util.spec_from_file_location("placement_existing_decoder005", path)
existing = importlib.util.module_from_spec(spec)
spec.loader.exec_module(existing)


class RecordDecoder(existing.RecordDecoder):
    def decode(self, record):
        result = super().decode(record)
        fields = result["authority"]
        counts = existing.present(fields, "2c")
        count = existing.present(counts, "0")
        values = existing.present(counts, "4")
        if len(values) != count:
            raise RuntimeError("native demand vector count differs")
        result["counts"] = [existing.present(value, "2") - 0x8000 for value in values]
        references = [field for field in fields if field["offset"] == "50"]
        if len(references) != 1:
            raise RuntimeError("one placement field descriptor required")
        field = references[0]
        result["placement_present"] = field["present"]
        result["placement_source"] = None
        if field["present"]:
            reference = field["value"]
            result["placement_source"] = dict(
                Registry=existing.present(reference, "0"),
                Family=existing.present(reference, "4") - 1,
                Index=existing.present(reference, "6") - 0x8000,
            )
        return result
