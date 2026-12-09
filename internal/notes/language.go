package notes

// Note languages. Analyses and transcript translations are written in the note language.
var appLanguageNames = map[string]string{
	"ja": "Japanese (日本語)",
	"en": "English",
	"zh": "Simplified Chinese (简体中文)",
	// Traditional Chinese for Taiwan: script and vocabulary.
	"zh-Hant": "Traditional Chinese as used in Taiwan (繁體中文・台灣用語: Traditional characters only, never Simplified; Taiwan vocabulary such as 軟體, 資訊, 影片, 網路, 簡訊, 行動電話)",
}

// ValidLanguage reports whether l is a supported note language.
func ValidLanguage(l string) bool {
	_, ok := appLanguageNames[l]
	return ok
}

// Languages lists the supported note languages.
func Languages() []string { return []string{"ja", "en", "zh", "zh-Hant"} }
