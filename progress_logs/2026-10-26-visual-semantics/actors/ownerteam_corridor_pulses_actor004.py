"""Bounded controller travel on the unchanged, measured Moon corridor.

The caller supplies its owned Docker command and the existing full owner/pose
read. Neutral is acknowledged before every expensive read and after any pulse,
including exception cleanup. No memory, capture, mission or sensor write occurs.
"""
import json
import math
import time


def walk_capture_corridor(call, guard, original_player, *, docker, control,
                          now=time.time, sleep=time.sleep):
    start = [-296.38336181640625, -348.9523620605469]
    end = [-296.76953125, -353.63458251953125]
    goal = [-296.6849060058594, -352.5979309082031]
    segment = [end[i] - start[i] for i in range(2)]
    length2 = sum(value * value for value in segment)

    def neutral(label):
        return call(label, docker + ['python3', control, 'pad', 'set',
                    '--lx', '128', '--ly', '128', '--rx', '128', '--ry', '128',
                    '--ttl-ms', '1500'])

    def checked_pose(label):
        neutral(label + '-neutral')
        sleep(.12)
        value = json.loads(call(label, guard).stdout)
        if (value['guardian'] != original_player['guardian'] or
                value['player']['address'] != original_player['player']['address']):
            raise RuntimeError('ordinary approach changed the owned player')
        position = value['player']['position']
        relative = [position[i] - start[i] for i in range(2)]
        along = sum(relative[i] * segment[i] for i in range(2)) / length2
        lateral = math.hypot(*(relative[i] - along * segment[i] for i in range(2)))
        if not -.04 <= along <= 1.04 or lateral > .35 or not -1.1 <= position[2] <= -.55:
            raise RuntimeError('ordinary approach left the measured supported corridor')
        return value

    began = now()
    near_waypoint = False
    try:
        for step in range(12):
            observed = checked_pose('walk-pose-%02d' % step)
            delta = [goal[i] - observed['player']['position'][i] for i in range(2)]
            distance = math.hypot(*delta)
            if distance <= .9:
                near_waypoint = True
                break
            if now() - began >= 8:
                break
            yaw = observed['player']['angles'][0]
            forward = delta[0] * math.cos(yaw) + delta[1] * math.sin(yaw)
            right = delta[0] * math.sin(yaw) - delta[1] * math.cos(yaw)
            magnitude = min(.65, max(.3, distance / 2))
            try:
                call('bounded-stick-pulse-%02d' % step,
                     docker + ['python3', control, 'pad', 'stick', 'left',
                               '--x=' + str(magnitude * right / distance),
                               '--y=' + str(-magnitude * forward / distance),
                               '--duration', '0.18'])
            finally:
                # Never leave a held stick while the caller reads or handles
                # an uncertain helper failure. Refusal propagates; no retry.
                neutral('after-pulse-neutral-%02d' % step)
        arrival = checked_pose('walk-arrival')
        return dict(near_waypoint=near_waypoint, arrival_observation=arrival,
                    limit='Navigation assistance only. Exact prior corridor bounds retained; actual contact/prompt/defense acknowledgement decide eligibility.')
    finally:
        try:
            neutral('final-neutral')
        finally:
            call('clear-owned-input', docker + ['python3', control, 'pad', 'clear', '--all'])
