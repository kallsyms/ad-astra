// Both installed com01 branches use their own authored controllers.
// Counts, cadence and stable branch choice are reconstructed server policy.
var DustPalaceEncounterPolicy = {
    "activity": "dust-palace-taken",
    "branches": {
        "taken": {
            "defenders": [
                [
                    "sq_office_gate_rusher_taken_1",
                    "sq_office_gate_rusher_taken_2",
                    "sq_office_gate_mini_boss_taken"
                ],
                [
                    "sq_atrium_upstairs_rusher_taken_1",
                    "sq_atrium_upstairs_rusher_taken_2",
                    "sq_atrium_miniboss_taken",
                    "sq_atrium_miniboss_support_taken[0]",
                    "sq_atrium_miniboss_support_taken[1]"
                ],
                [
                    "sq_gate_taken_miniboss_1",
                    "sq_gate_taken_miniboss_2",
                    "sq_gate_taken_miniboss_support_1",
                    "sq_gate_taken_miniboss_support_2",
                    "sq_gate_taken_miniboss_support_3",
                    "sq_gate_taken_turrets[0]",
                    "sq_gate_taken_turrets[1]",
                    "sq_gate_taken_turrets[2]"
                ]
            ],
            "approach": {
                "atrium": [
                    "sq_atrium_door_blocker_taken",
                    "sq_atrium_snipers_taken",
                    "sq_atrium_upstairs_guards_taken_1",
                    "sq_atrium_upstairs_guards_taken_2",
                    "sq_atrium_upstairs_fodder_taken"
                ],
                "overwatch": [
                    "sq_foyer_taken_snipers_right",
                    "sq_foyer_taken_snipers_left",
                    "sq_foyer_taken_snipers_exit",
                    "sq_foyer_taken_replicant_1",
                    "sq_foyer_taken_door_blockers",
                    "sq_foyer_taken_door_major_blocker",
                    "sq_foyer_taken_door_major_blocker_support"
                ],
                "cortex": [
                    "sq_courtyard_faction_fight_taken",
                    "sq_courtyard_taken_blockers"
                ]
            }
        },
        "vex": {
            "defenders": [
                [
                    "sq_office_rush_vex[0]",
                    "sq_office_rush_vex[1]",
                    "sq_office_rush_vex[2]",
                    "sq_office_miniboss_vex"
                ],
                [
                    "sq_atrium_reinforcement_vex[0]",
                    "sq_atrium_reinforcement_vex[1]"
                ],
                [
                    "sq_reactor_vex_intro",
                    "sq_reactor_vex_boss",
                    "sq_reactor_vex_reinforcements[0]",
                    "sq_reactor_vex_reinforcements[1]",
                    "sq_reactor_vex_reinforcements[2]",
                    "sq_reactor_vex_boss_support[0]",
                    "sq_reactor_vex_boss_support[1]"
                ]
            ],
            "approach": {
                "atrium": [
                    "sq_atrium_intro_vex",
                    "sq_atrium_intro_upstairs_vex",
                    "sq_atrium_turret_vex"
                ],
                "overwatch": [
                    "sq_foyer_vex_faction_fight",
                    "sq_foyer_vex_anchor_1",
                    "sq_foyer_vex_anchor_2",
                    "sq_foyer_vex_anchor_3",
                    "sq_foyer_vex_support"
                ],
                "cortex": [
                    "sq_courtyard_faction_fight_taken",
                    "sq_courtyard_taken_blockers"
                ]
            },
            "populations": {
                "palace-entrance": "vex-palace-entrance",
                "defense-1": "vex-defense-1",
                "clear-atrium": "vex-clear-atrium",
                "defense-2": "vex-defense-2",
                "clear-overwatch": "vex-clear-overwatch",
                "defense-3": "vex-defense-3"
            }
        }
    },
    "blights": {
        "palace-entrance": [
            "office-0",
            "office-1"
        ],
        "defense-1": [
            "office-miniboss"
        ],
        "clear-atrium": [
            "atrium-downstairs",
            "atrium-0",
            "atrium-1"
        ],
        "defense-2": [
            "atrium-support-0",
            "atrium-support-1"
        ],
        "clear-overwatch": [
            "penthouse-0",
            "penthouse-1",
            "penthouse-2"
        ],
        "defense-3": [
            "gate-0",
            "gate-1",
            "gate-2",
            "gate-3"
        ]
    }
};
