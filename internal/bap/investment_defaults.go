package bap

import "github.com/kallsyms/ad-astra/internal/bapwire"

// Schema field identities and widths come from retail 1.24 descriptors.
// See notes/embedded-payload-layouts.md for capture provenance and verification.
func blackGardenRuntimeTemplate() bapwire.SchemaRecord {
	return bapwire.SchemaRecord{Schema: 0x80801732, Fields: bapwire.SchemaFields{
		0: {Scalar: 0x60000019d5aac2d9},
		1: {Fields: bapwire.SchemaFields{
			1: {Scalar: 0x1},
		}},
		2: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x80000000},
			1: {Scalar: 0x80000000},
			2: {Scalar: 0x8000},
		}},
		3: {Scalar: 0x98f3},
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
				0: {Scalar: 0x83b1},
			},
		}}},
		6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
			0: {Scalar: 0x80000000},
		}, Entries: map[int]bapwire.SchemaFields{}}},
	}}
}
func blackGardenClusterTemplate() bapwire.SchemaRecord {
	return bapwire.SchemaRecord{Schema: 0x80801732, Fields: bapwire.SchemaFields{
		0: {Scalar: 0x60000019d5b17f56},
		1: {Fields: bapwire.SchemaFields{
			1: {Scalar: 0x1},
		}},
		2: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x80000000},
			1: {Scalar: 0x80000000},
			2: {Scalar: 0x8000},
		}},
		3: {Scalar: 0x9887},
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
				0: {Scalar: 0x832e},
			},
			1: bapwire.SchemaFields{
				0: {Scalar: 0x832f},
			},
			2: bapwire.SchemaFields{
				0: {Scalar: 0x8330},
			},
			3: bapwire.SchemaFields{
				0: {Scalar: 0x8331},
			},
			4: bapwire.SchemaFields{
				0: {Scalar: 0x8332},
			},
			5: bapwire.SchemaFields{
				0: {Scalar: 0x8333},
			},
		}}},
		6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
			0: {Scalar: 0x80000000},
		}, Entries: map[int]bapwire.SchemaFields{}}},
	}}
}
func vaultItemTemplate() bapwire.SchemaRecord {
	return bapwire.SchemaRecord{Schema: 0x80801732, Fields: bapwire.SchemaFields{
		0: {Scalar: 0x60000019d4579372},
		1: {Fields: bapwire.SchemaFields{
			1: {Scalar: 0x1},
		}},
		2: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x80000001},
			1: {Scalar: 0x80000001},
			2: {Scalar: 0x8000},
		}},
		3: {Scalar: 0x8e0e},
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
			2: {Scalar: 0x8117},
			3: {Array: &bapwire.SchemaArray{Count: 36, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{
				0: bapwire.SchemaFields{
					0: {Scalar: 0x1},
				},
			}}},
			4: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{}, Entries: map[int]bapwire.SchemaFields{}}},
			5: {Scalar: 0x0},
		}},
		5: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
			0: {Scalar: 0x7fff},
		}, Entries: map[int]bapwire.SchemaFields{}}},
		6: {Array: &bapwire.SchemaArray{Count: 8, Default: bapwire.SchemaFields{
			0: {Scalar: 0x80000000},
		}, Entries: map[int]bapwire.SchemaFields{}}},
	}}
}
func vaultAccountTemplate() bapwire.SchemaRecord {
	return bapwire.SchemaRecord{Schema: 0x808018c7, Fields: bapwire.SchemaFields{
		6: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x8000000e},
			1: {Array: &bapwire.SchemaArray{Count: 326, Default: bapwire.SchemaFields{
				0: {Fields: bapwire.SchemaFields{}},
			}, Entries: map[int]bapwire.SchemaFields{
				200: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x8e0e},
						1: {Scalar: 0x60000019d4579372},
						2: {Scalar: 0x80000001},
						3: {Scalar: 0x8000000d},
					}},
				},
			}}},
		}},
		7: {Fields: bapwire.SchemaFields{
			0: {Scalar: 0x8004},
			1: {Scalar: 0x8004},
			2: {Array: &bapwire.SchemaArray{Count: 16, Default: bapwire.SchemaFields{
				0: {Fields: bapwire.SchemaFields{}},
			}, Entries: map[int]bapwire.SchemaFields{
				3: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x8003},
						1: {Scalar: 0x8000000d},
						2: {Scalar: 0x7},
					}},
				},
			}}},
		}},
	}}
}
func vaultSelectedTemplate() bapwire.SchemaRecord {
	return bapwire.SchemaRecord{Schema: 0x80801714, Fields: bapwire.SchemaFields{
		3: {Fields: bapwire.SchemaFields{
			1: {Array: &bapwire.SchemaArray{Count: 320, Default: bapwire.SchemaFields{
				0: {Fields: bapwire.SchemaFields{}},
			}, Entries: map[int]bapwire.SchemaFields{
				93: bapwire.SchemaFields{
					0: {Fields: bapwire.SchemaFields{
						0: {Scalar: 0x7fff},
						1: {Scalar: 0x0},
						2: {Scalar: 0x80000000},
						3: {Scalar: 0x80000000},
					}},
				},
			}}},
		}},
		9: {Fields: bapwire.SchemaFields{
			2: {Scalar: 0x80000e06},
			3: {Scalar: 0x80000096},
			4: {Scalar: 0x6a289830},
		}},
	}}
}
