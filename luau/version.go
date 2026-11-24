package luau

import (
	_ "embed"
)

//go:embed LUAU_VERSION
var LUAU_VERSION string

func GetLuauVersion() string {
	return LUAU_VERSION
}
