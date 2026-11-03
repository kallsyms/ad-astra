"""Compare measured Dock104 route poses with one authored trigger prism."""
import json
import math
from pathlib import Path

HERE=Path(__file__).resolve().parent
REPO=HERE.parents[3]


def polygon_test(point, volume):
    x,y,z=point
    vertices=volume['vertices']
    inside=False
    distances=[]
    for a,b in zip(vertices,vertices[1:]+vertices[:1]):
        if (a[1]>y)!=(b[1]>y) and x<(b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0]:
            inside=not inside
        dx,dy=b[0]-a[0],b[1]-a[1]
        t=max(0,min(1,((x-a[0])*dx+(y-a[1])*dy)/(dx*dx+dy*dy)))
        distances.append(math.hypot(x-a[0]-t*dx,y-a[1]-t*dy))
    return dict(source_prism_inside=inside and volume['minimum'][2]<z<volume['maximum'][2],xy_boundary_distance_m=min(distances),vertical_range=[volume['minimum'][2],volume['maximum'][2]])


def main():
    joined=json.loads((HERE/'join261.json').read_text())
    candidate=next(row for row in joined['candidates'] if row['key']=='7556a7bb:3:0')
    volume=candidate['volumes'][0]['volume']
    result=[]
    for name in ['restoration_dock_entry.json','guardian_complete.json']:
        path=REPO/'tools/input_examples/routes'/name
        for row in json.loads(path.read_text())['hops']:
            if row.get('from_bubble')==104 and row.get('to_bubble')==104 and row.get('position'):
                result.append(dict(route=str(path.relative_to(REPO)),id=row['id'],position=row['position'],**polygon_test(row['position'],volume)))
    inside=next(row for row in result if row['id']=='dock-combat-entrance')
    outside=next(row for row in result if row['id']=='dock_window_door')
    assert inside['source_prism_inside'] and inside['xy_boundary_distance_m']>10
    assert not outside['source_prism_inside'] and outside['xy_boundary_distance_m']>10
    output=dict(volume=volume['key'],candidate=candidate['key'],measured_route_poses=result,preferred_inside=inside,preferred_outside=outside,limits=['Pure polygon/prism calculation on exported source geometry, not native physical membership.','Inside pose was measured in Restoration; outside was measured in Guardian on the same Dock104 map. A future Restoration trial must freshly qualify collision/scene at the outside pose before field publication.','No invented landing coordinate, safe travel guarantee, active trigger/latch, runtime, field action or grade.'])
    (HERE/'geometry263.json').write_text(json.dumps(output,indent=2)+'\n')
    print(json.dumps(dict(status='PASS',source_inside=inside['id'],source_outside=outside['id'],inside_margin=inside['xy_boundary_distance_m'],outside_margin=outside['xy_boundary_distance_m'])))

if __name__=='__main__':main()
