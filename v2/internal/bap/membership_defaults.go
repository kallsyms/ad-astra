package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// Xander's offer materializer is a replicate_membership delta (808009ed),
// with 20 group records, 40 member records, and the nested load-event tail.
// The leading envelope bit is distinct from the schema's revision field.
func xanderMembershipRecord() bapwire.SchemaRecord {
	return bapwire.SchemaRecord{Schema: 0x808009ed, Fields: bapwire.SchemaFields{
		0: {Scalar: 0x18b},
		1: {Scalar: 0x2},
		2: {Array: &bapwire.SchemaArray{Count: 20, Default: bapwire.SchemaFields{
			0: {Fields: bapwire.SchemaFields{}},
		}, Entries: map[int]bapwire.SchemaFields{
			1: bapwire.SchemaFields{
				0: {Fields: bapwire.SchemaFields{
					1: {Fields: bapwire.SchemaFields{
						1: {Fields: bapwire.SchemaFields{
							1: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x1},
								1: {Scalar: 0xd1640aff},
								2: {Scalar: 0x80000000},
								3: {Scalar: 0x1},
								4: {Scalar: 0x2},
								6: {Fields: bapwire.SchemaFields{
									1: {Scalar: 0x1},
									2: {Fields: bapwire.SchemaFields{
										1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
									}},
								}},
							}},
							2: {Scalar: 0x4},
							4: {Scalar: 0x2},
						}},
					}},
				}},
			},
		}}},
		3: {Fields: bapwire.SchemaFields{
			0: {Array: &bapwire.SchemaArray{Count: 40, Default: bapwire.SchemaFields{
				0: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x7fffffff},
					1: {Scalar: 0x1},
					2: {Fields: bapwire.SchemaFields{
						1: {Scalar: 0x1},
					}},
					4: {Fields: bapwire.SchemaFields{
						2: {Array: &bapwire.SchemaArray{Count: 20, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
						3: {Fields: bapwire.SchemaFields{
							1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
						}},
					}},
				}},
			}, Entries: map[int]bapwire.SchemaFields{
				0: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000000},
						1: {Scalar: 0x1},
						2: {Fields: bapwire.SchemaFields{
							0: {Scalar: 0x1},
							1: {Scalar: 0x2},
							2: {Scalar: 0x2},
						}},
						3: {Scalar: 0x2},
						4: {Fields: bapwire.SchemaFields{
							2: {Array: &bapwire.SchemaArray{Count: 20, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
								1: bapwire.SchemaFields{
									0: {Scalar: 0x4},
								},
							}}},
							3: {Fields: bapwire.SchemaFields{
								1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
							}},
						}},
					}},
				},
				1: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000018},
						1: {Scalar: 0x1},
						2: {Fields: bapwire.SchemaFields{
							0: {Scalar: 0x6},
							1: {Scalar: 0x2},
							2: {Scalar: 0x2},
							3: {Scalar: 0x1},
						}},
						3: {Scalar: 0x12},
						4: {Fields: bapwire.SchemaFields{
							0: {Scalar: 0x5},
							2: {Array: &bapwire.SchemaArray{Count: 20, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
								0: bapwire.SchemaFields{
									0: {Scalar: 0x4},
								},
								1: bapwire.SchemaFields{
									0: {Scalar: 0x4},
								},
								2: bapwire.SchemaFields{
									0: {Scalar: 0x1},
								},
								3: bapwire.SchemaFields{
									0: {Scalar: 0x4},
								},
								4: bapwire.SchemaFields{
									0: {Scalar: 0x12},
								},
								5: bapwire.SchemaFields{
									0: {Scalar: 0x3},
								},
							}}},
							3: {Fields: bapwire.SchemaFields{
								1: {Array: &bapwire.SchemaArray{Count: 0, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
							}},
						}},
					}},
				},
			}}},
			1: {Fields: bapwire.SchemaFields{
				1: {Scalar: 0x1},
				2: {Scalar: 0x80000000},
			}},
			2: {Fields: bapwire.SchemaFields{
				0: {Scalar: 0x1},
				1: {Fields: bapwire.SchemaFields{
					2: {Scalar: 0x811c9dc5},
				}},
			}},
		}},
	}}
}

func xanderMembershipBody() ([]byte, error) {
	var w SchemaBitWriter
	w.WriteBit(true)
	if err := xanderMembershipRecord().WriteTo(&w); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}
