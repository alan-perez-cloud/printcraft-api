package main

import (
	_ "embed"
)

// Fuentes de la marca, embebidas en el binario (licencia SIL OFL, ver assets/fonts).
// Así la EC2 no necesita archivos de fuente nuevos para el encabezado y las instrucciones.

//go:embed assets/fonts/syne-latin-800-normal.woff2
var fontSyne800 []byte

//go:embed assets/fonts/inter-latin-400-normal.woff2
var fontInter400 []byte

//go:embed assets/fonts/inter-latin-700-normal.woff2
var fontInter700 []byte

// alphabetDisplayName: nombre en inglés que se imprime en la hoja.
var alphabetDisplayName = map[string]string{
	"qwerty_us": "English (QWERTY)",
	"azerty_fr": "French (AZERTY)",
	"qwertz_de": "German (QWERTZ)",
	"russian":   "Russian",
	"hangul":    "Korean",
	"hiragana":  "Japanese (kana)",
	"cangjie":   "Chinese (Cangjie)",
}

// spaceWord: la palabra "espacio" en cada idioma, para el sticker de barra espaciadora.
var spaceWord = map[string]string{
	"qwerty_us": "SPACE",
	"azerty_fr": "ESPACE",
	"qwertz_de": "LEERTASTE",
	"russian":   "ПРОБЕЛ",
	"hangul":    "스페이스",
	"hiragana":  "スペース",
	"cangjie":   "空格",
}

// learningPhrase: "Estoy aprendiendo <idioma>" en ese idioma, más su traducción al inglés.
var learningPhrase = map[string][2]string{
	"russian":   {"Я учу русский", "I'm learning Russian"},
	"hangul":    {"한국어 공부 중", "I'm learning Korean"},
	"hiragana":  {"日本語を勉強中", "I'm learning Japanese"},
	"azerty_fr": {"J'apprends le français", "I'm learning French"},
	"qwertz_de": {"Ich lerne Deutsch", "I'm learning German"},
	"cangjie":   {"我在學中文", "I'm learning Chinese"},
	"qwerty_us": {"I'm learning English", ""},
}

var keyModeName = map[string]string{
	"white": "Light keys",
	"black": "Dark keys",
	"gray":  "Gray keys",
}

func displayName(alphabet string) string {
	if n, ok := alphabetDisplayName[alphabet]; ok {
		return n
	}
	return formatAlphabetLabel(alphabet)
}

// Tecla L·P·C del favicon (logo_leprintcraft.svg), en coordenadas SVG de 110×110.
const (
	logoPathL = "M16.7578 30V14H19.1719V27.9219H26.4219V30H16.7578Z"
	logoPathP = "M37.084 88V28.96H63.57C67.8887 28.96 71.5787 29.698 74.64 31.174C77.756 32.65 80.134 34.7273 81.774 37.406C83.4687 40.0847 84.316 43.2553 84.316 46.918C84.316 50.526 83.4687 53.6967 81.774 56.43C80.0793 59.1633 77.7013 61.2953 74.64 62.826C71.5787 64.302 67.8887 65.04 63.57 65.04H45.366V56.676H63.078C66.4673 56.676 69.064 55.8013 70.868 54.052C72.7267 52.3027 73.656 49.9247 73.656 46.918C73.656 43.966 72.7267 41.6427 70.868 39.948C69.064 38.2533 66.4673 37.406 63.078 37.406H47.744V88H37.084Z"
	logoPathC = "M93.0469 85.2031H90.6094C90.5156 84.6823 90.3411 84.224 90.0859 83.8281C89.8307 83.4323 89.5182 83.0964 89.1484 82.8203C88.7786 82.5443 88.3646 82.3359 87.9063 82.1953C87.4531 82.0547 86.9714 81.9844 86.4609 81.9844C85.5391 81.9844 84.7135 82.2161 83.9844 82.6797C83.2604 83.1432 82.6875 83.8229 82.2656 84.7187C81.849 85.6146 81.6406 86.7083 81.6406 88C81.6406 89.3021 81.849 90.401 82.2656 91.2969C82.6875 92.1927 83.263 92.8698 83.9922 93.3281C84.7214 93.7865 85.5417 94.0156 86.4531 94.0156C86.9583 94.0156 87.4375 93.9479 87.8906 93.8125C88.349 93.6719 88.763 93.4661 89.1328 93.1953C89.5026 92.9245 89.8151 92.5937 90.0703 92.2031C90.3307 91.8073 90.5104 91.3542 90.6094 90.8438L93.0469 90.8516C92.9167 91.638 92.6641 92.362 92.2891 93.0234C91.9193 93.6797 91.4427 94.2474 90.8594 94.7266C90.2813 95.2005 89.6198 95.5677 88.875 95.8281C88.1302 96.0885 87.3177 96.2187 86.4375 96.2187C85.0521 96.2187 83.8177 95.8906 82.7344 95.2344C81.651 94.5729 80.7969 93.6276 80.1719 92.3984C79.5521 91.1693 79.2422 89.7031 79.2422 88C79.2422 86.2917 79.5547 84.8255 80.1797 83.6016C80.8047 82.3724 81.6589 81.4297 82.7422 80.7734C83.8255 80.112 85.0573 79.7812 86.4375 79.7812C87.2865 79.7812 88.0781 79.9036 88.8125 80.1484C89.5521 80.388 90.2161 80.7422 90.8047 81.2109C91.3932 81.6745 91.8802 82.2422 92.2656 82.9141C92.651 83.5807 92.9115 84.3437 93.0469 85.2031Z"
)
