//go:build !cgo

package qdes

import "unsafe"

const _KEY1 = "!@#)(NHLiuy*$%^&"
const _KEY2 = "123ZXC!@#)(*$%^&"
const _KEY3 = "!@#)(*$%^&abcDEF"

func funcDes(buff []byte, key []byte, length int) {
	var schedule [16][6]byte
	desKeySetup(key, &schedule, _DESEncrypt)
	for i := 0; i < length; i += 8 {
		desCrypt(buff[i:i+8], buff[i:i+8], &schedule)
	}
}

func funcDdes(buff []byte, key []byte, length int) {
	var schedule [16][6]byte
	desKeySetup(key, &schedule, _DESDecrypt)
	for i := 0; i < length; i += 8 {
		desCrypt(buff[i:i+8], buff[i:i+8], &schedule)
	}
}

// 歌词解密
func LyricDecode_(content []byte) {
	length := len(content)
	funcDdes(content, unsafe.Slice(unsafe.StringData(_KEY1), len(_KEY1)), length)
	funcDes(content, unsafe.Slice(unsafe.StringData(_KEY2), len(_KEY2)), length)
	funcDdes(content, unsafe.Slice(unsafe.StringData(_KEY3), len(_KEY3)), length)
}

// 歌词加密
func LyricEncode_(content []byte) {
	length := len(content)
	// 与LyricDecode_相反的顺序和操作
	funcDes(content, unsafe.Slice(unsafe.StringData(_KEY3), len(_KEY3)), length)
	funcDdes(content, unsafe.Slice(unsafe.StringData(_KEY2), len(_KEY2)), length)
	funcDes(content, unsafe.Slice(unsafe.StringData(_KEY1), len(_KEY1)), length)
}
