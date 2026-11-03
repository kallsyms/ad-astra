#!/usr/bin/env python3
"""Verify the existing Summary header and TIME label before any field write."""
import base64
import json
from pathlib import Path
import zlib
from PIL import Image


def white_mask(image, region):
    crop = image.convert('RGB').crop(tuple(region))
    return bytes(int(min(pixel) >= 140 and max(pixel) - min(pixel) <= 35) for pixel in crop.getdata())


def verify(path, reference=None):
    reference = reference or Path(__file__).with_name('summary-ui-reference022.json')
    expected = json.loads(Path(reference).read_text())
    with Image.open(path) as image:
        if image.size != (1280, 720):
            raise ValueError('Summary image is not the qualified1280x720 layout')
        scores = {}
        for name, item in expected['regions'].items():
            baseline = zlib.decompress(base64.b64decode(item['mask_zlib_base64']))
            current = white_mask(image, item['region'])
            intersection = sum(a and b for a, b in zip(baseline, current))
            denominator = sum(baseline) + sum(current)
            score = 2 * intersection / denominator if denominator else 0
            scores[name] = score
            if score < item['minimum_f1']:
                raise ValueError(f'expected Summary/TIME page absent: {name} white-maskF1={score:.3f}')
    return {'page': 'Mission Summary with TIME label', 'scores': scores,
            'reference_original_root_review': 169}
