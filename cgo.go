//go:build cgo

package qdes

//#include "lib/main.c"
import "C"
import "unsafe"

// 歌词解密
func LyricDecode_(data []byte) {
	C.LyricDecode_((*C.uchar)(unsafe.SliceData(data)), C.int(len(data)))
}

// 歌词加密
func LyricEncode_(data []byte) {
	C.LyricEncode_((*C.uchar)(unsafe.SliceData(data)), C.int(len(data)))
}
