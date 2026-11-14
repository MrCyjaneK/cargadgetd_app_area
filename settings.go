package main

import (
	"sync"

	"github.com/mrcyjanek/cargadgetd_sdk/cfg"
)

const areaSetEnabled = 0

var (
	areaSettingsMu  sync.Mutex
	areaSettingsErr string
)

func areaSettingsCount() int { return 1 }

func areaSettingsLabel(i int) string {
	if i == areaSetEnabled {
		return "Enabled"
	}
	return ""
}

func areaSettingsType(i int) int {
	if i == areaSetEnabled {
		return 0
	}
	return -1
}

func areaEnabled() bool {
	on, ok := cfg.OwnBool("area", "enabled")
	if !ok {
		return true
	}
	return on
}

func areaSettingsGetBool(i int) int {
	if i != areaSetEnabled || !areaEnabled() {
		return 0
	}
	return 1
}

func areaSettingsSetBool(i, v int) int {
	areaClear()
	if i != areaSetEnabled {
		return areaFail("not a bool")
	}
	if v != 0 && v != 1 {
		return areaFail("not a bool")
	}
	val := "off"
	if v == 1 {
		val = "on"
	}
	if err := cfg.OwnSet("area", "enabled", val); err != nil {
		return areaFail(err.Error())
	}
	if v == 0 {
		areaApp.release()
	}
	return 0
}

func areaSettingsSetEnum(int, string) int {
	areaClear()
	return areaFail("not an enum")
}

func areaSettingsSetInt(int, int) int {
	areaClear()
	return areaFail("not an int")
}

func areaClear() {
	areaSettingsMu.Lock()
	areaSettingsErr = ""
	areaSettingsMu.Unlock()
}

func areaFail(msg string) int {
	areaSettingsMu.Lock()
	areaSettingsErr = msg
	areaSettingsMu.Unlock()
	return 1
}
