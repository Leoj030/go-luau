package version

import "github.com/Leoj030/go-luau/luau"

func Luau() string {
	return luau.GetLuauVersion()
}
