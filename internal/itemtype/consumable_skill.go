package itemtype

// ConsumableSkill expands a legacy byte-sized item reference to its GX skill ID.
func ConsumableSkill(id uint32, skill uint16, rank, special uint8) uint16 {
	if rank < 1 || rank > 3 || (special != 0 && special != 50) {
		return skill
	}
	switch {
	case id == 100255 && skill == 71:
		return 327
	case id >= 44099 && id <= 44101 && skill == 20:
		return 276
	case id >= 44102 && id <= 44104 && skill == 21:
		return 277
	case id >= 44105 && id <= 44107 && skill == 22:
		return 278
	case id >= 44108 && id <= 44110 && skill == 23:
		return 279
	case (id == 44091 || id == 44153 || id == 44223) && skill == 14:
		return 270
	case (id == 44090 || id == 44154 || id == 44224) && skill == 13:
		return 269
	case (id == 44089 || id == 44152 || id == 44225) && skill == 12:
		return 268
	case id >= 100092 && id <= 100094 && skill == 1:
		return 257
	case id >= 100095 && id <= 100097 && skill == 0:
		return 256
	case id >= 100098 && id <= 100100 && skill == 2:
		return 258
	case id >= 100101 && id <= 100103 && skill == 3:
		return 259
	case id >= 100104 && id <= 100106 && skill == 4:
		return 260
	case id == 100114 && skill == 6:
		return 262
	case id >= 100118 && id <= 100120 && skill == 7:
		return 263
	case id >= 100121 && id <= 100123 && skill == 8:
		return 264
	case id >= 100124 && id <= 100126 && skill == 9:
		return 265
	case id == 100134 && skill == 15:
		return 271
	case id == 100135 && skill == 16:
		return 272
	case (id == 44213 || id == 44214) && skill == 17:
		return 273
	case (id == 44217 || id == 44218 || id == 44221 || id == 100200) && skill == 18:
		return 274
	case (id == 44219 || id == 44220 || id == 44222 || id == 100201) && skill == 19:
		return 275
	case id >= 100145 && id <= 100147 && skill == 24:
		return 280
	case id >= 100148 && id <= 100150 && skill == 25:
		return 281
	case id >= 100151 && id <= 100153 && skill == 26:
		return 282
	case id >= 100154 && id <= 100156 && skill == 27:
		return 283
	case id >= 100157 && id <= 100159 && skill == 28:
		return 284
	case id >= 100160 && id <= 100162 && skill == 29:
		return 285
	}
	return skill
}
