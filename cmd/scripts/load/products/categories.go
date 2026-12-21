package main

const fallbackCategory = "Diversos"

var categoryByOldId = map[int]string{
	1: "Massas", 2: "Massas", 6: "Massas", 13: "Massas", 14: "Massas", 15: "Massas",
	16: "Massas", 17: "Massas", 18: "Massas", 19: "Massas", 20: "Massas", 21: "Massas",
	22: "Massas", 23: "Massas", 36: "Massas", 47: "Massas", 49: "Massas", 51: "Massas",
	56: "Massas", 57: "Massas", 58: "Massas", 59: "Massas", 61: "Massas", 62: "Massas",
	64: "Massas", 66: "Massas", 84: "Massas", 85: "Massas", 100: "Massas", 102: "Massas",
	129: "Massas", 138: "Massas", 140: "Massas", 141: "Massas", 193: "Massas", 194: "Massas",
	195: "Massas", 198: "Massas", 199: "Massas", 200: "Massas", 277: "Massas", 293: "Massas",
	294: "Massas", 305: "Massas", 309: "Massas",

	9: "Molhos", 10: "Molhos", 67: "Molhos", 68: "Molhos", 69: "Molhos", 70: "Molhos",
	113: "Molhos", 118: "Molhos", 175: "Molhos", 295: "Molhos", 296: "Molhos", 297: "Molhos",

	104: "Bebidas", 105: "Bebidas", 106: "Bebidas", 107: "Bebidas", 108: "Bebidas", 109: "Bebidas",
	160: "Bebidas", 161: "Bebidas", 181: "Bebidas", 196: "Bebidas", 287: "Bebidas", 344: "Bebidas",

	25: "Carnes", 33: "Carnes", 110: "Carnes", 114: "Carnes", 116: "Carnes", 117: "Carnes",
	123: "Carnes", 128: "Carnes", 136: "Carnes", 137: "Carnes", 139: "Carnes", 144: "Carnes",
	156: "Carnes",

	3: "Saladas", 4: "Saladas", 32: "Saladas", 60: "Saladas", 63: "Saladas", 184: "Saladas",

	65: "Sobremesas", 119: "Sobremesas", 120: "Sobremesas", 121: "Sobremesas", 122: "Sobremesas",
	130: "Sobremesas", 131: "Sobremesas", 176: "Sobremesas", 178: "Sobremesas", 192: "Sobremesas",
	203: "Sobremesas", 341: "Sobremesas", 345: "Sobremesas",

	258: "Pizzas", 259: "Pizzas", 260: "Pizzas", 261: "Pizzas", 262: "Pizzas", 263: "Pizzas",
	264: "Pizzas", 265: "Pizzas", 266: "Pizzas", 267: "Pizzas", 268: "Pizzas", 269: "Pizzas",
	270: "Pizzas", 271: "Pizzas", 272: "Pizzas", 273: "Pizzas", 274: "Pizzas", 275: "Pizzas",
	281: "Pizzas", 284: "Pizzas", 285: "Pizzas", 286: "Pizzas", 288: "Pizzas", 289: "Pizzas",
	290: "Pizzas", 311: "Pizzas", 312: "Pizzas", 313: "Pizzas", 314: "Pizzas", 315: "Pizzas",
	316: "Pizzas", 317: "Pizzas", 318: "Pizzas", 319: "Pizzas", 320: "Pizzas", 321: "Pizzas",
	322: "Pizzas", 323: "Pizzas", 324: "Pizzas", 325: "Pizzas", 326: "Pizzas", 327: "Pizzas",
	328: "Pizzas", 329: "Pizzas", 330: "Pizzas", 331: "Pizzas", 332: "Pizzas", 333: "Pizzas",
	334: "Pizzas", 335: "Pizzas", 336: "Pizzas", 337: "Pizzas", 338: "Pizzas", 339: "Pizzas",
	340: "Pizzas", 342: "Pizzas", 343: "Pizzas",

	37: "Salgados", 38: "Salgados", 45: "Salgados", 46: "Salgados", 186: "Salgados", 197: "Salgados",
	298: "Salgados", 299: "Salgados", 300: "Salgados", 301: "Salgados", 304: "Salgados", 306: "Salgados",

	35: "Diversos", 115: "Diversos", 126: "Diversos", 169: "Diversos", 170: "Diversos", 171: "Diversos",
	172: "Diversos", 173: "Diversos", 174: "Diversos", 180: "Diversos", 280: "Diversos", 303: "Diversos",
	307: "Diversos", 308: "Diversos",
}
