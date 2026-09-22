package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// Deltas global activity state, decoded with native schema 80800b8f.
func patrolDeltasGlobalActivity() bapwire.SchemaRecord {
	return bapwire.SchemaRecord{Schema: 0x80800b8f, Fields: bapwire.SchemaFields{
		0: {Scalar: 0x1},
		1: {Scalar: 0x1},
		4: {Scalar: 0x80000016},
		5: {Array: &bapwire.SchemaArray{Count: 64, Default: bapwire.SchemaFields{
			0: {Scalar: 0x7f},
		}, Entries: map[int]bapwire.SchemaFields{
			0: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			1: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			2: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			3: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			4: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			5: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			6: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			7: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			8: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			9: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			10: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			11: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			12: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			13: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			14: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			15: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			16: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			17: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			18: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			19: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			20: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
			21: bapwire.SchemaFields{
				0: {Scalar: 0x80},
			},
		}}},
		6: {Scalar: 0x31},
		7: {Scalar: 0xa9276ae3},
		8: {Scalar: 0xe354f1ea},
		9: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x1},
			1: {Fields: bapwire.SchemaFields{
				1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
			}},
			2: {Scalar: 0x811c9dc5},
			4: {Scalar: 0x6a6c3ccd},
			5: {Fields: bapwire.SchemaFields{
				1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
			}},
			6: {Fields: bapwire.SchemaFields{
				0: {Scalar: 0x1},
				1: {Scalar: 0x805a},
				2: {Scalar: 0x7f},
				3: {Fields: bapwire.SchemaFields{
					0: {Array: &bapwire.SchemaArray{Count: 40, Default: bapwire.SchemaFields{
						0: {Scalar: 0x80},
					}, Entries: map[int]bapwire.SchemaFields{}}},
				}},
				4: {Scalar: 0x811c9dc5},
			}},
			7: {Scalar: 0x805a},
			8: {Scalar: 0x7fff},
			9: {Scalar: 0x7fffffff},
			10: {Fields: bapwire.SchemaFields{
				0: {Array: &bapwire.SchemaArray{Count: 40, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80},
				}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0xf0},
					},
					1: bapwire.SchemaFields{
						0: {Scalar: 0xe1},
					},
					2: bapwire.SchemaFields{
						0: {Scalar: 0xf4},
					},
					3: bapwire.SchemaFields{
						0: {Scalar: 0xf2},
					},
					4: bapwire.SchemaFields{
						0: {Scalar: 0xef},
					},
					5: bapwire.SchemaFields{
						0: {Scalar: 0xec},
					},
					6: bapwire.SchemaFields{
						0: {Scalar: 0xdf},
					},
					7: bapwire.SchemaFields{
						0: {Scalar: 0xe4},
					},
					8: bapwire.SchemaFields{
						0: {Scalar: 0xe5},
					},
					9: bapwire.SchemaFields{
						0: {Scalar: 0xec},
					},
					10: bapwire.SchemaFields{
						0: {Scalar: 0xf4},
					},
					11: bapwire.SchemaFields{
						0: {Scalar: 0xe1},
					},
					12: bapwire.SchemaFields{
						0: {Scalar: 0xf3},
					},
					13: bapwire.SchemaFields{
						0: {Scalar: 0xdf},
					},
					14: bapwire.SchemaFields{
						0: {Scalar: 0xe3},
					},
					15: bapwire.SchemaFields{
						0: {Scalar: 0xef},
					},
					16: bapwire.SchemaFields{
						0: {Scalar: 0xed},
					},
					17: bapwire.SchemaFields{
						0: {Scalar: 0xb0},
					},
					18: bapwire.SchemaFields{
						0: {Scalar: 0xb1},
					},
				}}},
			}},
		}},
	}}
}
