package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// Reconstructed June 16 investment mutations. Unknown fields are indexed by
// the retail schema descriptor, not by byte offsets. See notes/embedded-payload-layouts.md.
func initialQuestProgression() ResourceList {
	return ResourceList{Parents: []ResourceParent{
		{Type: 4, Key: 0x4000000007bad13f, Sequence: 15, Flags: 0, Children: []ResourceChild{
			{Token: 0xeb6ac38, Key: 0x60000019d4579597, Body: nil},
			{Token: 0xeb6ac38, Key: 0x60000019d45798ec, Body: nil},
			{Token: 0xeb6ac38, Key: 0x60000019d42416a9, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaRuntimeItem, Fields: bapwire.SchemaFields{
				4: {Fields: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80001072},
						1: {Scalar: 0x800003e8},
						2: {Scalar: 0x800003e8},
					}},
				}},
			}})},
			{Token: 0xeb6ac38, Key: 0x60000019d5b18090, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaRuntimeItem, Fields: bapwire.SchemaFields{
				0: {Scalar: 0x60000019d5b18090},
				1: {Fields: bapwire.SchemaFields{
					1: {Scalar: 0x1},
				}},
				2: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
					1: {Scalar: 0x80000000},
					2: {Scalar: 0x8000},
				}},
				3: {Scalar: 0x8dbe},
				4: {Fields: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000000},
						1: {Scalar: 0x80000000},
						2: {Scalar: 0x80000000},
						3: {Scalar: 0x7fff},
					}},
					1: {Array: &bapwire.SchemaArray{Count: 5, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{
							0: {Array: &bapwire.SchemaArray{Count: 2, Default: bapwire.SchemaFields{
								0: {Scalar: 0x7f},
							}, Entries: map[int]bapwire.SchemaFields{}}},
							1: {Scalar: 0x7f},
						}},
					}, Entries: map[int]bapwire.SchemaFields{}}},
					2: {Scalar: 0x8088},
					3: {Array: &bapwire.SchemaArray{Count: 36, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					4: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					5: {Scalar: 0x0},
				}},
				5: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x7fff},
				}, Entries: map[int]bapwire.SchemaFields{}}},
				6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{}}},
			}})},
			{Token: 0xeb6ac38, Key: 0x60000019d5b1808f, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaRuntimeItem, Fields: bapwire.SchemaFields{
				0: {Scalar: 0x60000019d5b1808f},
				1: {Fields: bapwire.SchemaFields{
					1: {Scalar: 0x1},
				}},
				2: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
					1: {Scalar: 0x80000000},
					2: {Scalar: 0x8000},
				}},
				3: {Scalar: 0x98b4},
				4: {Fields: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000000},
						1: {Scalar: 0x80000000},
						2: {Scalar: 0x80000000},
						3: {Scalar: 0x7fff},
					}},
					1: {Array: &bapwire.SchemaArray{Count: 5, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{
							0: {Array: &bapwire.SchemaArray{Count: 2, Default: bapwire.SchemaFields{
								0: {Scalar: 0x7f},
							}, Entries: map[int]bapwire.SchemaFields{}}},
							1: {Scalar: 0x7f},
						}},
					}, Entries: map[int]bapwire.SchemaFields{}}},
					2: {Scalar: 0x7fff},
					3: {Array: &bapwire.SchemaArray{Count: 36, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					4: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					5: {Scalar: 0x0},
				}},
				5: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x7fff},
				}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0x8366},
					},
				}}},
				6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{}}},
			}})},
			{Token: 0xb5df2907, Key: 0x4000000007bad13f, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaAccountInvestment, Fields: bapwire.SchemaFields{
				10: {Array: &bapwire.SchemaArray{Count: 2560, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
					378: bapwire.SchemaFields{
						0: {Scalar: 0x3},
					},
					1981: bapwire.SchemaFields{
						0: {Scalar: 0x3},
					},
				}}},
			}})},
			{Token: 0xeb4b8439, Key: 0x200000000ef35ec8, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaSelectedCharacter, Fields: bapwire.SchemaFields{
				3: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8000003d},
					1: {Array: &bapwire.SchemaArray{Count: 320, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						123: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8dbe},
								1: {Scalar: 0x60000019d5b18090},
								3: {Scalar: 0x8000003c},
							}},
						},
						278: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x98b4},
								1: {Scalar: 0x60000019d5b1808f},
								3: {Scalar: 0x8000003b},
							}},
						},
					}}},
				}},
				4: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8008},
					1: {Scalar: 0x8008},
					2: {Array: &bapwire.SchemaArray{Count: 16, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						5: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8005},
								1: {Scalar: 0x8000001f},
								2: {Scalar: 0xb},
							}},
						},
						6: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8006},
								1: {Scalar: 0x8000003b},
								2: {Scalar: 0x4},
								3: {Scalar: 0x1},
							}},
						},
						7: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8007},
								1: {Scalar: 0x8000003c},
								2: {Scalar: 0x8},
							}},
						},
					}}},
				}},
				5: {Array: &bapwire.SchemaArray{Count: 20, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416a9},
					},
					1: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416a4},
					},
					2: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416a5},
					},
					3: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d457a789},
					},
					4: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416a7},
					},
					5: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416a8},
					},
					6: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d4484597},
					},
					9: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d5b18090},
					},
					11: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416ab},
					},
					12: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416ad},
					},
					13: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d42416ae},
					},
					14: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d457b32e},
					},
					15: bapwire.SchemaFields{
						0: {Scalar: 0x60000019d424127f},
					},
				}}},
				8: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x25},
					1: {Array: &bapwire.SchemaArray{Count: 37, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						3: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x800003e8},
								1: {Scalar: 0x800003e8},
								2: {Scalar: 0x800003e8},
							}},
						},
						5: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x80001072},
								1: {Scalar: 0x800003e8},
								2: {Scalar: 0x800003e8},
							}},
						},
					}}},
				}},
				9: {Fields: bapwire.SchemaFields{
					2: {Scalar: 0x80000e9f},
					3: {Scalar: 0x80000083},
					4: {Scalar: 0x6a31db93},
				}},
				10: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000004},
				}},
				11: {Array: &bapwire.SchemaArray{Count: 2048, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
					154: bapwire.SchemaFields{
						0: {Scalar: 0x3},
					},
				}}},
				12: {Array: &bapwire.SchemaArray{Count: 1024, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{
					32: bapwire.SchemaFields{
						0: {Scalar: 0x7fffffff},
					},
					36: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
					83: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
				}}},
			}})},
		}},
	}}
}
func initialQuestCharacter() ResourceList {
	return ResourceList{Parents: []ResourceParent{
		{Type: 0, Key: 0x4000000007bad13f, Sequence: 3, Flags: 0, Children: []ResourceChild{
			{Token: 0x30d274d2, Key: 0x200000000ef35ec8, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaWorldCharacter, Fields: bapwire.SchemaFields{
				3: {Fields: bapwire.SchemaFields{
					1: {Scalar: 0x4033ab14},
					2: {Scalar: 0x4033ab14},
					6: {Array: &bapwire.SchemaArray{Count: 20, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						9: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x60000019d5b18090},
								1: {Scalar: 0x8dbe},
								3: {Scalar: 0x8912},
								5: {Array: &bapwire.SchemaArray{Count: 6, Default: bapwire.SchemaFields{
									0: {Fields: bapwire.SchemaFields{}},
								}, Entries: map[int]bapwire.SchemaFields{
									0: bapwire.SchemaFields{
										0: {Fields: bapwire.SchemaFields{
											1: {Scalar: 0x9742},
										}},
									},
								}}},
							}},
						},
					}}},
				}},
				4: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x3f4eac55},
				}},
			}})},
		}},
	}}
}
func rahoolDecryption() ResourceList {
	return ResourceList{Parents: []ResourceParent{
		{Type: 4, Key: 0x4000000007bad13f, Sequence: 351, Flags: 0, Children: []ResourceChild{
			{Token: 0xeb6ac38, Key: 0x60000019d5b19ad0, Body: nil},
			{Token: 0xeb6ac38, Key: 0x60000019d5b179f9, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaRuntimeItem, Fields: bapwire.SchemaFields{
				0: {Scalar: 0x60000019d5b179f9},
				1: {Fields: bapwire.SchemaFields{
					1: {Scalar: 0x1},
				}},
				2: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000006},
					1: {Scalar: 0x80000006},
					2: {Scalar: 0x8000},
				}},
				3: {Scalar: 0x8149},
				4: {Fields: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000000},
						1: {Scalar: 0x80000000},
						2: {Scalar: 0x80000000},
						3: {Scalar: 0x8007},
					}},
					1: {Array: &bapwire.SchemaArray{Count: 5, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{
							0: {Array: &bapwire.SchemaArray{Count: 2, Default: bapwire.SchemaFields{
								0: {Scalar: 0x7f},
							}, Entries: map[int]bapwire.SchemaFields{}}},
							1: {Scalar: 0x7f},
						}},
					}, Entries: map[int]bapwire.SchemaFields{}}},
					2: {Scalar: 0x8027},
					3: {Array: &bapwire.SchemaArray{Count: 36, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
						0: bapwire.SchemaFields{
							0: {Scalar: 0x4},
						},
						1: bapwire.SchemaFields{
							0: {Scalar: 0x1},
						},
					}}},
					4: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
						0: bapwire.SchemaFields{
							0: {Scalar: 0x4b},
						},
						2: bapwire.SchemaFields{
							0: {Scalar: 0x5c},
						},
					}}},
					5: {Scalar: 0x0},
				}},
				5: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x7fff},
				}, Entries: map[int]bapwire.SchemaFields{}}},
				6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{}}},
			}})},
			{Token: 0xb5df2907, Key: 0x4000000007bad13f, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaAccountInvestment, Fields: bapwire.SchemaFields{
				8: {Array: &bapwire.SchemaArray{Count: 128, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
					67: bapwire.SchemaFields{
						0: {Scalar: 0x80000001},
					},
				}}},
			}})},
			{Token: 0xeb4b8439, Key: 0x200000000ef35ec8, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaSelectedCharacter, Fields: bapwire.SchemaFields{
				3: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8000005c},
					1: {Array: &bapwire.SchemaArray{Count: 320, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						74: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8149},
								1: {Scalar: 0x60000019d5b179f9},
								3: {Scalar: 0x8000005b},
							}},
						},
					}}},
				}},
				4: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8000},
					1: {Scalar: 0x8030},
					2: {Array: &bapwire.SchemaArray{Count: 16, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						15: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x802f},
								1: {Scalar: 0x8000005b},
								2: {Scalar: 0x4},
							}},
						},
					}}},
				}},
				8: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x25},
					1: {Array: &bapwire.SchemaArray{Count: 37, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						13: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8000001e},
								1: {Scalar: 0x8000001e},
								2: {Scalar: 0x8000001e},
							}},
						},
					}}},
				}},
				9: {Fields: bapwire.SchemaFields{
					2: {Scalar: 0x8000198b},
					3: {Scalar: 0x80000b6f},
					4: {Scalar: 0x6a31e67f},
				}},
				10: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000021},
				}},
				12: {Array: &bapwire.SchemaArray{Count: 1024, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0x8000001e},
					},
					32: bapwire.SchemaFields{
						0: {Scalar: 0x7fffffff},
					},
					36: bapwire.SchemaFields{
						0: {Scalar: 0x800000c8},
					},
					48: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
					83: bapwire.SchemaFields{
						0: {Scalar: 0x800001f4},
					},
					84: bapwire.SchemaFields{
						0: {Scalar: 0x800000c8},
					},
				}}},
			}})},
		}},
	}}
}
func xanderQuestAcceptance() ResourceList {
	return ResourceList{Parents: []ResourceParent{
		{Type: 4, Key: 0x4000000007bad13f, Sequence: 353, Flags: 0, Children: []ResourceChild{
			{Token: 0xeb4b8439, Key: 0x200000000ef35ec8, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaSelectedCharacter, Fields: bapwire.SchemaFields{
				3: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8000005d},
					1: {Array: &bapwire.SchemaArray{Count: 320, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						282: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x972c},
								1: {Scalar: 0x60000019d5b18973},
								2: {Scalar: 0x80000001},
								3: {Scalar: 0x8000005c},
							}},
						},
					}}},
				}},
				4: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8001},
					1: {Scalar: 0x8031},
					2: {Array: &bapwire.SchemaArray{Count: 16, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						0: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8030},
								1: {Scalar: 0x8000005c},
								3: {Scalar: 0x1},
							}},
						},
					}}},
				}},
				9: {Fields: bapwire.SchemaFields{
					2: {Scalar: 0x800019d8},
					3: {Scalar: 0x80000bbc},
					4: {Scalar: 0x6a31e6cc},
				}},
				10: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000022},
				}},
				12: {Array: &bapwire.SchemaArray{Count: 1024, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0x8000001e},
					},
					25: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
					32: bapwire.SchemaFields{
						0: {Scalar: 0x7fffffff},
					},
					36: bapwire.SchemaFields{
						0: {Scalar: 0x800000c8},
					},
					48: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
					83: bapwire.SchemaFields{
						0: {Scalar: 0x800001f4},
					},
					84: bapwire.SchemaFields{
						0: {Scalar: 0x800000c8},
					},
				}}},
			}})},
			{Token: 0xeb6ac38, Key: 0x60000019d5b18973, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaRuntimeItem, Fields: bapwire.SchemaFields{
				0: {Scalar: 0x60000019d5b18973},
				1: {Fields: bapwire.SchemaFields{
					1: {Scalar: 0x1},
				}},
				2: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
					1: {Scalar: 0x80000000},
					2: {Scalar: 0x8000},
				}},
				3: {Scalar: 0x972c},
				4: {Fields: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000000},
						1: {Scalar: 0x80000000},
						2: {Scalar: 0x80000000},
						3: {Scalar: 0x7fff},
					}},
					1: {Array: &bapwire.SchemaArray{Count: 5, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{
							0: {Array: &bapwire.SchemaArray{Count: 2, Default: bapwire.SchemaFields{
								0: {Scalar: 0x7f},
							}, Entries: map[int]bapwire.SchemaFields{}}},
							1: {Scalar: 0x7f},
						}},
					}, Entries: map[int]bapwire.SchemaFields{}}},
					2: {Scalar: 0x7fff},
					3: {Array: &bapwire.SchemaArray{Count: 36, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					4: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					5: {Scalar: 0x0},
				}},
				5: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x7fff},
				}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0x81b2},
					},
				}}},
				6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{}}},
			}})},
		}},
	}}
}
func sterlingItemReceived() ResourceList {
	return ResourceList{Parents: []ResourceParent{
		{Type: 4, Key: 0x4000000007bad13f, Sequence: 395, Flags: 0, Children: []ResourceChild{
			{Token: 0xeb4b8439, Key: 0x200000000ef35ec8, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaSelectedCharacter, Fields: bapwire.SchemaFields{
				3: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000070},
					1: {Array: &bapwire.SchemaArray{Count: 320, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						3: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								2: {Scalar: 0x80000003},
								3: {Scalar: 0x8000006f},
							}},
						},
						5: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x9623},
								2: {Scalar: 0x80000001},
								3: {Scalar: 0x8000006e},
							}},
						},
						20: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x7fff},
								2: {Scalar: 0x80000000},
								3: {Scalar: 0x80000000},
							}},
						},
						59: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x954b},
								1: {Scalar: 0x60000019d5b18807},
								2: {Scalar: 0x80000001},
								3: {Scalar: 0x8000006d},
							}},
						},
					}}},
				}},
				4: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8009},
					1: {Scalar: 0x8049},
					2: {Array: &bapwire.SchemaArray{Count: 16, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						6: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8046},
								1: {Scalar: 0x8000006d},
								2: {Scalar: 0x4},
							}},
						},
						7: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8047},
								1: {Scalar: 0x8000006e},
								2: {Scalar: 0x4},
							}},
						},
						8: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x8048},
								1: {Scalar: 0x8000006f},
								3: {Scalar: 0x0},
							}},
						},
					}}},
				}},
				9: {Fields: bapwire.SchemaFields{
					2: {Scalar: 0x80001ad2},
					3: {Scalar: 0x80000cb6},
					4: {Scalar: 0x6a31e7c6},
				}},
				10: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000033},
				}},
			}})},
			{Token: 0xeb6ac38, Key: 0x60000019d5b18807, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaRuntimeItem, Fields: bapwire.SchemaFields{
				0: {Scalar: 0x60000019d5b18807},
				1: {Fields: bapwire.SchemaFields{
					1: {Scalar: 0x1},
				}},
				2: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
					1: {Scalar: 0x80000028},
					2: {Scalar: 0x8000},
				}},
				3: {Scalar: 0x954b},
				4: {Fields: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000000},
						1: {Scalar: 0x80000000},
						2: {Scalar: 0x80000000},
						3: {Scalar: 0x8008},
					}},
					1: {Array: &bapwire.SchemaArray{Count: 5, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{
							0: {Array: &bapwire.SchemaArray{Count: 2, Default: bapwire.SchemaFields{
								0: {Scalar: 0x7f},
							}, Entries: map[int]bapwire.SchemaFields{}}},
							1: {Scalar: 0x7f},
						}},
					}, Entries: map[int]bapwire.SchemaFields{}}},
					2: {Scalar: 0x843e},
					3: {Array: &bapwire.SchemaArray{Count: 36, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
						0: bapwire.SchemaFields{
							0: {Scalar: 0x1},
						},
						6: bapwire.SchemaFields{
							0: {Scalar: 0x1},
						},
						7: bapwire.SchemaFields{
							0: {Scalar: 0x1},
						},
					}}},
					4: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
						0: bapwire.SchemaFields{
							0: {Scalar: 0x96},
						},
						1: bapwire.SchemaFields{
							0: {Scalar: 0x85},
						},
						2: bapwire.SchemaFields{
							0: {Scalar: 0x1},
						},
						3: bapwire.SchemaFields{
							0: {Scalar: 0x1},
						},
						5: bapwire.SchemaFields{
							0: {Scalar: 0x2},
						},
					}}},
					5: {Scalar: 0x0},
				}},
				5: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x7fff},
				}, Entries: map[int]bapwire.SchemaFields{}}},
				6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{}}},
			}})},
		}},
	}}
}
func sterlingContainerClaim() ResourceList {
	return ResourceList{Parents: []ResourceParent{
		{Type: 4, Key: 0x4000000007bad13f, Sequence: 391, Flags: 0, Children: []ResourceChild{
			{Token: 0xb5df2907, Key: 0x4000000007bad13f, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaAccountInvestment, Fields: bapwire.SchemaFields{
				6: {Fields: bapwire.SchemaFields{
					1: {Array: &bapwire.SchemaArray{Count: 326, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						0: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x7fff},
								2: {Scalar: 0x80000000},
								3: {Scalar: 0x80000000},
							}},
						},
					}}},
				}},
			}})},
			{Token: 0xeb4b8439, Key: 0x200000000ef35ec8, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaSelectedCharacter, Fields: bapwire.SchemaFields{
				3: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000067},
					1: {Array: &bapwire.SchemaArray{Count: 320, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						20: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								2: {Scalar: 0x80000003},
								3: {Scalar: 0x80000066},
							}},
						},
					}}},
				}},
				4: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8000},
					1: {Scalar: 0x8040},
					2: {Array: &bapwire.SchemaArray{Count: 16, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						15: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x803f},
								1: {Scalar: 0x80000066},
							}},
						},
					}}},
				}},
				9: {Fields: bapwire.SchemaFields{
					2: {Scalar: 0x80001aae},
					3: {Scalar: 0x80000c92},
					4: {Scalar: 0x6a31e7a2},
				}},
				10: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x8000002a},
				}},
			}})},
		}},
	}}
}
func questStep98BA() ResourceList {
	return ResourceList{Parents: []ResourceParent{
		{Type: 4, Key: 0x4000000007bad13f, Sequence: 388, Flags: 0, Children: []ResourceChild{
			{Token: 0xeb6ac38, Key: 0x60000019d5aaacaf, Body: nil},
			{Token: 0xeb6ac38, Key: 0x60000019d5b19243, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaRuntimeItem, Fields: bapwire.SchemaFields{
				0: {Scalar: 0x60000019d5b19243},
				1: {Fields: bapwire.SchemaFields{
					1: {Scalar: 0x1},
				}},
				2: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
					1: {Scalar: 0x80000000},
					2: {Scalar: 0x8000},
				}},
				3: {Scalar: 0x98ba},
				4: {Fields: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x80000000},
						1: {Scalar: 0x80000000},
						2: {Scalar: 0x80000000},
						3: {Scalar: 0x7fff},
					}},
					1: {Array: &bapwire.SchemaArray{Count: 5, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{
							0: {Array: &bapwire.SchemaArray{Count: 2, Default: bapwire.SchemaFields{
								0: {Scalar: 0x7f},
							}, Entries: map[int]bapwire.SchemaFields{}}},
							1: {Scalar: 0x7f},
						}},
					}, Entries: map[int]bapwire.SchemaFields{}}},
					2: {Scalar: 0x7fff},
					3: {Array: &bapwire.SchemaArray{Count: 36, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					4: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
					5: {Scalar: 0x0},
				}},
				5: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x7fff},
				}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0x836d},
					},
				}}},
				6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{}}},
			}})},
			{Token: 0xeb4b8439, Key: 0x200000000ef35ec8, Body: mustMarshalSchema(bapwire.SchemaRecord{Schema: bapwire.SchemaSelectedCharacter, Fields: bapwire.SchemaFields{
				3: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000065},
					1: {Array: &bapwire.SchemaArray{Count: 320, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						278: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x98ba},
								1: {Scalar: 0x60000019d5b19243},
								3: {Scalar: 0x80000064},
								4: {Scalar: 0x80000000},
							}},
						},
					}}},
				}},
				4: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x800e},
					1: {Scalar: 0x803e},
					2: {Array: &bapwire.SchemaArray{Count: 16, Default: bapwire.SchemaFields{
						0: {Fields: bapwire.SchemaFields{}},
					}, Entries: map[int]bapwire.SchemaFields{
						12: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x803c},
								1: {Scalar: 0x80000061},
								2: {Scalar: 0xb},
							}},
						},
						13: bapwire.SchemaFields{
							0: {Fields: bapwire.SchemaFields{
								0: {Scalar: 0x803d},
								1: {Scalar: 0x80000064},
								2: {Scalar: 0x4},
								3: {Scalar: 0x0},
							}},
						},
					}}},
				}},
				9: {Fields: bapwire.SchemaFields{
					2: {Scalar: 0x80001a97},
					3: {Scalar: 0x80000c7b},
					4: {Scalar: 0x6a31e78b},
				}},
				10: {Fields: bapwire.SchemaFields{
					0: {Scalar: 0x80000028},
				}},
				12: {Array: &bapwire.SchemaArray{Count: 1024, Default: bapwire.SchemaFields{
					0: {Scalar: 0x80000000},
				}, Entries: map[int]bapwire.SchemaFields{
					0: bapwire.SchemaFields{
						0: {Scalar: 0x8000001e},
					},
					25: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
					32: bapwire.SchemaFields{
						0: {Scalar: 0x7fffffff},
					},
					36: bapwire.SchemaFields{
						0: {Scalar: 0x8000012c},
					},
					48: bapwire.SchemaFields{
						0: {Scalar: 0x800000c8},
					},
					75: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
					83: bapwire.SchemaFields{
						0: {Scalar: 0x800002bc},
					},
					84: bapwire.SchemaFields{
						0: {Scalar: 0x800000c8},
					},
					90: bapwire.SchemaFields{
						0: {Scalar: 0x80000064},
					},
				}}},
			}})},
		}},
	}}
}
func mustMarshalSchema(record bapwire.SchemaRecord) []byte {
	data, err := record.Marshal()
	if err != nil {
		panic(err)
	}
	return data
}
