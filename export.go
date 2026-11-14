package main

/*
#cgo CFLAGS: -I${SRCDIR}/include
#define CARGADGETD_APP_IMPLEMENT_PLAY
#include "cargadgetd/cg_app.h"
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
*/
import "C"

import (
	"image"
	"time"
	"unsafe"
)

var (
	areaNameC    = C.CString("Area")
	areaIDC      = C.CString("area")
	enabledLabel = C.CString("Enabled")
	iconC        *C.uint8_t
	gHost        *C.struct_cargadgetd_host
	areaErrC     *C.char
)

func hostAttention(kind int) {
	if gHost == nil {
		return
	}
	C.cargadgetd_host_attention(gHost, areaIDC, C.int(kind))
}

func ensureIconC() {
	if iconC != nil {
		return
	}
	loadIcon()
	if len(iconPix) == 0 {
		return
	}
	n := C.size_t(len(iconPix))
	iconC = (*C.uint8_t)(C.malloc(n))
	if iconC == nil {
		return
	}
	C.memcpy(unsafe.Pointer(iconC), unsafe.Pointer(&iconPix[0]), n)
}

//export cargadgetd_app_area_icon
func cargadgetd_app_area_icon(w, h *C.int) *C.uint8_t {
	ensureIconC()
	if w != nil {
		*w = C.int(iconW)
	}
	if h != nil {
		*h = C.int(iconH)
	}
	return iconC
}

//export cargadgetd_app_area_init
func cargadgetd_app_area_init(host *C.struct_cargadgetd_host) {
	gHost = host
	areaApp.attn = hostAttention
}

//export cargadgetd_app_area_draw
func cargadgetd_app_area_draw(rgba *C.uint32_t, w, h, stride, context C.int) {
	if rgba == nil || w < 1 || h < 1 || stride < w*4 {
		return
	}
	pix := unsafe.Slice((*uint8)(unsafe.Pointer(rgba)), int(h)*int(stride))
	dst := &image.RGBA{Pix: pix, Stride: int(stride), Rect: image.Rect(0, 0, int(w), int(h))}
	areaApp.paint(dst, time.Now(), int(context))
}

//export cargadgetd_app_area_touch
func cargadgetd_app_area_touch(C.int, C.int, C.int) {}

//export cargadgetd_app_area_pause
func cargadgetd_app_area_pause() {}

//export cargadgetd_app_area_resume
func cargadgetd_app_area_resume() {}

//export cargadgetd_app_area_stop
func cargadgetd_app_area_stop() {}

//export cargadgetd_app_area_name
func cargadgetd_app_area_name() *C.char { return areaNameC }

//export cargadgetd_app_area_gps_fix
func cargadgetd_app_area_gps_fix(hasPos C.int, lat, lon, acc C.double, hasSpeed, kmh, hasCourse C.int, course C.double, err *C.char) {
	_, _, _, _ = acc, hasCourse, course, err
	areaApp.GPSFix(hasPos != 0, float64(lat), float64(lon), hasSpeed != 0, int(kmh))
}

//export cargadgetd_app_area_settings_count
func cargadgetd_app_area_settings_count() C.int { return C.int(areaSettingsCount()) }

//export cargadgetd_app_area_settings_label
func cargadgetd_app_area_settings_label(i C.int) *C.char {
	if areaSettingsLabel(int(i)) == "" {
		return nil
	}
	return enabledLabel
}

//export cargadgetd_app_area_settings_type
func cargadgetd_app_area_settings_type(i C.int) C.int { return C.int(areaSettingsType(int(i))) }

//export cargadgetd_app_area_settings_enum_values
func cargadgetd_app_area_settings_enum_values(C.int) *C.char { return nil }

//export cargadgetd_app_area_settings_get_bool
func cargadgetd_app_area_settings_get_bool(i C.int) C.int {
	return C.int(areaSettingsGetBool(int(i)))
}

//export cargadgetd_app_area_settings_get_enum
func cargadgetd_app_area_settings_get_enum(C.int) *C.char { return nil }

//export cargadgetd_app_area_settings_get_int
func cargadgetd_app_area_settings_get_int(C.int) C.int { return 0 }

//export cargadgetd_app_area_settings_set_bool
func cargadgetd_app_area_settings_set_bool(i, v C.int) C.int {
	return C.int(areaSettingsSetBool(int(i), int(v)))
}

//export cargadgetd_app_area_settings_set_enum
func cargadgetd_app_area_settings_set_enum(C.int, *C.char) C.int {
	return C.int(areaSettingsSetEnum(0, ""))
}

//export cargadgetd_app_area_settings_set_int
func cargadgetd_app_area_settings_set_int(C.int, C.int) C.int {
	return C.int(areaSettingsSetInt(0, 0))
}

//export cargadgetd_app_area_settings_error
func cargadgetd_app_area_settings_error() *C.char {
	areaSettingsMu.Lock()
	msg := areaSettingsErr
	areaSettingsMu.Unlock()
	if areaErrC != nil {
		C.free(unsafe.Pointer(areaErrC))
		areaErrC = nil
	}
	if msg == "" {
		return nil
	}
	areaErrC = C.CString(msg)
	return areaErrC
}

func main() {}
