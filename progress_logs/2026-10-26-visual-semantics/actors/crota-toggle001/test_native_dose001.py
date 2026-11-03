from copy import deepcopy
import unittest
from dose_contract001 import segment, comparable
from clock_window002 import qualified_clock_window


def observation(tick, loaded, now):
    return dict(clock_identity=[100,30,1023969417],bindings=[123],slot=2,
                tick=tick,loaded=loaded,clock_time=now)


class DoseCases(unittest.TestCase):
    def run_segment(self, rows, **kw):
        state = dict(now=0,cleared=0,holds=0)
        rows=iter(rows)
        def read():
            r=next(rows);state["now"]=r["clock_time"];return r
        def clear():state["cleared"]+=1
        def hold():state["holds"]+=1
        result=segment(read,hold,clear,lambda row:None,slot=2,cap=12,
                       monotonic=lambda:state["now"],sleep=lambda seconds:None,**kw)
        return result,state

    def test_19_54_hz_is_measured_not_a_semantic_refusal(self):
        def row(tick,now):return dict(native_clock=dict(pointer=100,hz=30,seconds_per_tick_word=1023969417,
                                                      tick=tick,read_interval_unix=[now,now+.0001]))
        r=qualified_clock_window(row(100,1),row(138,2.945))
        self.assertLess(r["midpoint_hz"],20)
        self.assertGreater(r["midpoint_hz"],19.5)

    def test_heavy_stops_at_actual33_rounds_despite_slow_wall_pacing(self):
        rows=[observation(100,49,0)]+[observation(100+5*i,49-i,.25*i) for i in range(1,34)]
        report,state=self.run_segment(rows,rounds=33)
        self.assertEqual((report["rounds"],report["ticks"]),(33,165))
        self.assertEqual(state["cleared"],1)

    def test_primary_uses_native_ticks_not_four_wall_seconds(self):
        rows=[observation(100,49,0)]+[observation(100+5*i,49-i,.25*i) for i in range(1,25)]
        report,_=self.run_segment(rows,ticks=120)
        self.assertEqual(report["ticks"],120)
        self.assertEqual(report["wall_seconds"],6)

    def test_stall_clock_reset_refill_wrong_binding_and_timeout_release(self):
        for change in (dict(tick=99),dict(loaded=50),dict(bindings=[999]),dict(clock_time=13)):
            with self.subTest(change=change):
                rows=iter([observation(100,49,0),dict(observation(101,48,.1),**change)])
                cleared=[];now=[0]
                def read():r=next(rows);now[0]=r["clock_time"];return r
                with self.assertRaises((RuntimeError,StopIteration)):
                    segment(read,lambda:None,lambda:cleared.append(True),lambda row:None,
                            slot=2,cap=12,rounds=33,monotonic=lambda:now[0],sleep=lambda x:None)
                self.assertEqual(cleared,[True])

    def test_ammo_and_native_pacing_drift_refuse_against_A(self):
        a={n:dict(clock_identity=[100,30,1],rounds=r,ticks=t,pacing_hz=19.54)
           for n,r,t in (("heavy",33,165),("primary",24,120))}
        comparable(a,deepcopy(a))
        for change in (dict(rounds=35),dict(ticks=140),dict(pacing_hz=23),dict(clock_identity=[200,30,1])):
            b=deepcopy(a);b["primary"].update(change)
            with self.subTest(change=change),self.assertRaises(RuntimeError):comparable(a,b)

    def test_uncertain_tick_brackets_refuse_even_with_advancing_midpoint(self):
        a=dict(native_clock=dict(pointer=100,hz=30,seconds_per_tick_word=1,tick=0,read_interval_unix=[1,2]))
        b=dict(native_clock=dict(pointer=100,hz=30,seconds_per_tick_word=1,tick=30,read_interval_unix=[3,4]))
        with self.assertRaisesRegex(RuntimeError,"uncertainty"):qualified_clock_window(a,b)


if __name__=="__main__":unittest.main()
