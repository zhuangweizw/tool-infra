package utils

const TABLE_KEY_DEFAULT  = "K100001"

func IsIdNotEmpty(id string) bool {
	if id != "" && id != TABLE_KEY_DEFAULT && id != "0" {
		return true
	} else {
		return false
	}
}

func IsIdEmpty(id string) bool {
	if id != "" && id != TABLE_KEY_DEFAULT && id != "0" {
		return false
	} else {
		return true
	}
}

func FormatId(id string) string {
	if id == TABLE_KEY_DEFAULT {
		return ""
	}
	return id
}

func FormatEmptyId(id string) string {
	if id == "" {
		return TABLE_KEY_DEFAULT
	}
	return id
}

func CheckId(id *string) {
	if *id == "" {
		*id = TABLE_KEY_DEFAULT
	}
}
