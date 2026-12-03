// Map 21 positions in native F4 index order, rounded from the installed
// encounter export. The three spinner anchors are right, left, and bottom.
// The named ten-member placement groups overlap geographically.
var spinners = [
    [535.55,-210.88,3.36],
    [465.42,-211.46,5.48],
    [460.88,-280.51,3.83]
];
var positions = [
    [514.29,-200.76,10.84], [513.68,-224.16,9.05], [485.42,-224.82,4.12], [505.35,-251.27,13.89],
    [515.48,-268.45,23.99], [501.45,-194.55,11.93], [498.27,-238.95,9.22], [462.10,-241.76,8.37],
    [450.20,-244.12,12.51], [513.41,-259.57,23.44], [506.58,-213.80,8.67], [490.29,-195.10,11.86],
    [491.93,-205.21,11.84], [498.65,-219.47,13.56], [490.12,-217.87,4.04], [514.58,-241.93,2.93],
    [492.01,-240.23,9.08], [515.69,-250.52,9.05], [481.02,-235.47,3.14], [521.41,-262.96,29.36],
    [496.35,-256.99,17.74], [501.35,-258.61,12.92], [483.75,-283.16,12.48], [464.51,-245.57,13.83],
    [453.05,-253.08,17.61], [481.61,-270.45,9.05], [496.09,-270.06,9.16], [474.54,-289.09,17.51],
    [488.94,-257.44,2.68], [453.67,-235.18,8.29], [490.51,-211.62,6.90], [506.62,-233.69,3.19],
    [521.51,-242.60,9.64], [498.72,-249.75,9.19], [457.92,-261.30,12.49], [494.50,-252.99,14.41],
    [473.69,-252.86,3.53], [488.10,-262.91,4.60], [481.86,-251.24,2.36], [502.27,-278.70,13.87]
];
var firstBeacon = 3;
var openingCount = 9;
var circuits = [
    // Native ordinary contacts and timely Square in the right lane.
    [5,17,34,18],
    // Source-screened walking circuit with a return to the bottom spinner.
    [40,31,41,39]
];

function distanceSquared(a, b) {
    var x = a[0] - b[0], y = a[1] - b[1], z = (a[2] - b[2]) * 1.5;
    return x*x + y*y + z*z;
}

var beacons = positions.map(function(position, offset) {
    var nearest = 0;
    for (var station = 1; station < spinners.length; station++) {
        if (distanceSquared(position,spinners[station]) < distanceSquared(position,spinners[nearest]))
            nearest = station;
    }
    return {id:firstBeacon+offset, position:position, station:nearest};
});

function random(seed, epoch, salt) {
    var value = (seed ^ Math.imul(epoch,0x9e3779b9) ^ Math.imul(salt,0x85722173)) >>> 0;
    if (!value) value = 1;
    return function(count) {
        value ^= value << 13;
        value ^= value >>> 17;
        value ^= value << 5;
        return (value >>> 0) % count;
    };
}

function opening(seed, epoch) {
    var pick = random(seed,epoch,0);
    var layout = circuits[pick(circuits.length)].slice();
    function add(candidates) {
        var unoffered = candidates.filter(function(beacon) { return layout.indexOf(beacon.id) < 0; });
        if (unoffered.length) layout.push(unoffered[pick(unoffered.length)].id);
    }
    // Nine is the reconstruction's budget. The retail camera provides a
    // simultaneous count lower bound and local choices, with no exact quota.
    for (var station = 0; station < spinners.length; station++) {
        var area = beacons.filter(function(beacon) { return beacon.station === station; });
        add(area.filter(function(beacon) {
            return beacon.position[2] >= 8 && beacon.position[2] < 18;
        }));
        if (area.filter(function(beacon) { return layout.indexOf(beacon.id) >= 0; }).length < 2)
            add(area);
    }
    while (layout.length < openingCount) add(beacons);
    return layout.sort(function(a,b) { return a-b; });
}

function replacement(seed, epoch, original, unavailable, anchor) {
    var source = beacons[original-firstBeacon];
    if (!source) return null;
    var base = beacons[anchor-firstBeacon] || source;
    var candidates = beacons.filter(function(beacon) {
        var x = beacon.position[0] - source.position[0];
        var y = beacon.position[1] - source.position[1];
        return beacon.id !== original && !unavailable[beacon.id] &&
            x*x + y*y >= 6*6 &&
            Math.abs(beacon.position[2]-source.position[2]) <= 6.5 &&
            Math.abs(beacon.position[2]-base.position[2]) <= 6.5 &&
            distanceSquared(beacon.position,source.position) <= 42*42 &&
            distanceSquared(beacon.position,base.position) <= 42*42;
    });
    // Revisit a local offer only after a different native lifecycle has
    // retired and the original site is available again.
    if (candidates.indexOf(base) >= 0) return base.id;
    candidates.sort(function(a,b) {
        var areaA = a.station === base.station ? 0 : 1;
        var areaB = b.station === base.station ? 0 : 1;
        return areaA - areaB || distanceSquared(a.position,base.position) -
            distanceSquared(b.position,base.position) || a.id-b.id;
    });
    if (!candidates.length) return null;
    var sameArea = candidates.filter(function(beacon) { return beacon.station === base.station; });
    var closest = (sameArea.length ? sameArea : candidates).slice(0,3);
    return closest[random(seed,epoch,original)(closest.length)].id;
}

function objective(beacon) {
    if (!Number.isInteger(beacon) || !beacons[beacon-firstBeacon]) return null;
    var offset = beacon-firstBeacon;
    var pool = Math.floor(offset/10), member = offset%10;
    // Native indices 31 and 32 name members 9 and 8 respectively.
    if (pool === 2 && member >= 8) member = 17-member;
    return "foundry-beacon-next-" + pool + "-" + member;
}

module.exports = {opening:opening, replacement:replacement, objective:objective};
