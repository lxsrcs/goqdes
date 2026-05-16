//go:build !cgo

package qdes

/** des.h */

/****************************** 宏定义 ******************************/

// const DESBlockSize = 8 // DES每次处理8个字节

/**************************** 数据类型 ****************************/

// type BYTE byte // 8位字节
// type _WORD uint32 // 32位字，若为16位机器则改为"long"

type _DESMode int32

const (
	_DESEncrypt _DESMode = iota
	_DESDecrypt
)

/** qdes.cpp */

/****************************** 宏定义 ******************************/

// 从左侧获取位 "b"，并向右移动 "c" 位
func _BITNUM(a []byte, b, c uint32) uint32 {
	return ((uint32(a[b/32*4+3-(b%32)/8]) >> (7 - (b % 8))) & 0x01) << c
}

func _BITNUMINTR(a, b, c uint32) byte {
	return byte(((a >> (31 - b)) & 0x00000001) << c)
}

func _BITNUMINTL(a, b, c uint32) uint32 {
	return (((a << b) & 0x80000000) >> c)
}

// 此宏将一个6位块转换为以第一位和最后一位定义的S-Box行
// 转换为以前两位定义的6位块。
func _SBOXBIT(a byte) byte {
	return (a & 0x20) | ((a & 0x1f) >> 1) | ((a & 0x01) << 4)
}

/**************************** 变量 *****************************/

const sbox1 = "\x0e\x04\r\x01\x02\x0f\v\b\x03\n\x06\f\x05\t\x00\a\x00\x0f\a\x04\x0e\x02\r\x01\n\x06\f\v\t\x05\x03\b\x04\x01\x0e\b\r\x06\x02\v\x0f\f\t\a\x03\n\x05\x00\x0f\f\b\x02\x04\t\x01\a\x05\v\x03\x0e\n\x00\x06\r"
const sbox2 = "\x0f\x01\b\x0e\x06\v\x03\x04\t\a\x02\r\f\x00\x05\n\x03\r\x04\a\x0f\x02\b\x0f\f\x00\x01\n\x06\t\v\x05\x00\x0e\a\v\n\x04\r\x01\x05\b\f\x06\t\x03\x02\x0f\r\b\n\x01\x03\x0f\x04\x02\v\x06\a\f\x00\x05\x0e\t"
const sbox3 = "\n\x00\t\x0e\x06\x03\x0f\x05\x01\r\f\a\v\x04\x02\b\r\a\x00\t\x03\x04\x06\n\x02\b\x05\x0e\f\v\x0f\x01\r\x06\x04\t\b\x0f\x03\x00\v\x01\x02\f\x05\n\x0e\a\x01\n\r\x00\x06\t\b\a\x04\x0f\x0e\x03\v\x05\x02\f"
const sbox4 = "\a\r\x0e\x03\x00\x06\t\n\x01\x02\b\x05\v\f\x04\x0f\r\b\v\x05\x06\x0f\x00\x03\x04\a\x02\f\x01\n\x0e\t\n\x06\t\x00\f\v\a\r\x0f\x01\x03\x0e\x05\x02\b\x04\x03\x0f\x00\x06\n\n\r\b\t\x04\x05\v\f\a\x02\x0e"
const sbox5 = "\x02\f\x04\x01\a\n\v\x06\b\x05\x03\x0f\r\x00\x0e\t\x0e\v\x02\f\x04\a\r\x01\x05\x00\x0f\n\x03\t\b\x06\x04\x02\x01\v\n\r\a\b\x0f\t\f\x05\x06\x03\x00\x0e\v\b\f\a\x01\x0e\x02\r\x06\x0f\x00\t\n\x04\x05\x03"
const sbox6 = "\f\x01\n\x0f\t\x02\x06\b\x00\r\x03\x04\x0e\a\x05\v\n\x0f\x04\x02\a\f\t\x05\x06\x01\r\x0e\x00\v\x03\b\t\x0e\x0f\x05\x02\b\f\x03\a\x00\x04\n\x01\r\v\x06\x04\x03\x02\f\t\x05\x0f\n\v\x0e\x01\a\x06\x00\b\r"
const sbox7 = "\x04\v\x02\x0e\x0f\x00\b\r\x03\f\t\a\x05\n\x06\x01\r\x00\v\a\x04\t\x01\n\x0e\x03\x05\f\x02\x0f\b\x06\x01\x04\v\r\f\x03\a\x0e\n\x0f\x06\b\x00\x05\t\x02\x06\v\r\b\x01\x04\n\a\t\x05\x00\x0f\x0e\x02\x03\f"
const sbox8 = "\r\x02\b\x04\x06\x0f\v\x01\n\t\x03\x0e\x05\x00\f\a\x01\x0f\r\b\n\x03\a\x04\f\x05\x06\v\x00\x0e\t\x02\a\v\x04\x01\t\f\x0e\x02\x00\x06\n\r\x0f\x03\x05\b\x02\x01\x0e\a\x04\n\b\r\x0f\f\t\x00\x03\x05\x06\v"

/*********************** 函数定义 ***********************/

// 初始（逆）置换步骤
func _IP(state *[2]uint32, in []byte) {
	state[0] = _BITNUM(in, 57, 31) | _BITNUM(in, 49, 30) | _BITNUM(in, 41, 29) | _BITNUM(in, 33, 28) |
		_BITNUM(in, 25, 27) | _BITNUM(in, 17, 26) | _BITNUM(in, 9, 25) | _BITNUM(in, 1, 24) |
		_BITNUM(in, 59, 23) | _BITNUM(in, 51, 22) | _BITNUM(in, 43, 21) | _BITNUM(in, 35, 20) |
		_BITNUM(in, 27, 19) | _BITNUM(in, 19, 18) | _BITNUM(in, 11, 17) | _BITNUM(in, 3, 16) |
		_BITNUM(in, 61, 15) | _BITNUM(in, 53, 14) | _BITNUM(in, 45, 13) | _BITNUM(in, 37, 12) |
		_BITNUM(in, 29, 11) | _BITNUM(in, 21, 10) | _BITNUM(in, 13, 9) | _BITNUM(in, 5, 8) |
		_BITNUM(in, 63, 7) | _BITNUM(in, 55, 6) | _BITNUM(in, 47, 5) | _BITNUM(in, 39, 4) |
		_BITNUM(in, 31, 3) | _BITNUM(in, 23, 2) | _BITNUM(in, 15, 1) | _BITNUM(in, 7, 0)

	state[1] = _BITNUM(in, 56, 31) | _BITNUM(in, 48, 30) | _BITNUM(in, 40, 29) | _BITNUM(in, 32, 28) |
		_BITNUM(in, 24, 27) | _BITNUM(in, 16, 26) | _BITNUM(in, 8, 25) | _BITNUM(in, 0, 24) |
		_BITNUM(in, 58, 23) | _BITNUM(in, 50, 22) | _BITNUM(in, 42, 21) | _BITNUM(in, 34, 20) |
		_BITNUM(in, 26, 19) | _BITNUM(in, 18, 18) | _BITNUM(in, 10, 17) | _BITNUM(in, 2, 16) |
		_BITNUM(in, 60, 15) | _BITNUM(in, 52, 14) | _BITNUM(in, 44, 13) | _BITNUM(in, 36, 12) |
		_BITNUM(in, 28, 11) | _BITNUM(in, 20, 10) | _BITNUM(in, 12, 9) | _BITNUM(in, 4, 8) |
		_BITNUM(in, 62, 7) | _BITNUM(in, 54, 6) | _BITNUM(in, 46, 5) | _BITNUM(in, 38, 4) |
		_BITNUM(in, 30, 3) | _BITNUM(in, 22, 2) | _BITNUM(in, 14, 1) | _BITNUM(in, 6, 0)
}

// 逆初始置换步骤
func _InvIP(state *[2]uint32, in []byte) {
	in[3] = _BITNUMINTR(state[1], 7, 7) | _BITNUMINTR(state[0], 7, 6) | _BITNUMINTR(state[1], 15, 5) |
		_BITNUMINTR(state[0], 15, 4) | _BITNUMINTR(state[1], 23, 3) | _BITNUMINTR(state[0], 23, 2) |
		_BITNUMINTR(state[1], 31, 1) | _BITNUMINTR(state[0], 31, 0)

	in[2] = _BITNUMINTR(state[1], 6, 7) | _BITNUMINTR(state[0], 6, 6) | _BITNUMINTR(state[1], 14, 5) |
		_BITNUMINTR(state[0], 14, 4) | _BITNUMINTR(state[1], 22, 3) | _BITNUMINTR(state[0], 22, 2) |
		_BITNUMINTR(state[1], 30, 1) | _BITNUMINTR(state[0], 30, 0)

	in[1] = _BITNUMINTR(state[1], 5, 7) | _BITNUMINTR(state[0], 5, 6) | _BITNUMINTR(state[1], 13, 5) |
		_BITNUMINTR(state[0], 13, 4) | _BITNUMINTR(state[1], 21, 3) | _BITNUMINTR(state[0], 21, 2) |
		_BITNUMINTR(state[1], 29, 1) | _BITNUMINTR(state[0], 29, 0)

	in[0] = _BITNUMINTR(state[1], 4, 7) | _BITNUMINTR(state[0], 4, 6) | _BITNUMINTR(state[1], 12, 5) |
		_BITNUMINTR(state[0], 12, 4) | _BITNUMINTR(state[1], 20, 3) | _BITNUMINTR(state[0], 20, 2) |
		_BITNUMINTR(state[1], 28, 1) | _BITNUMINTR(state[0], 28, 0)

	in[7] = _BITNUMINTR(state[1], 3, 7) | _BITNUMINTR(state[0], 3, 6) | _BITNUMINTR(state[1], 11, 5) |
		_BITNUMINTR(state[0], 11, 4) | _BITNUMINTR(state[1], 19, 3) | _BITNUMINTR(state[0], 19, 2) |
		_BITNUMINTR(state[1], 27, 1) | _BITNUMINTR(state[0], 27, 0)

	in[6] = _BITNUMINTR(state[1], 2, 7) | _BITNUMINTR(state[0], 2, 6) | _BITNUMINTR(state[1], 10, 5) |
		_BITNUMINTR(state[0], 10, 4) | _BITNUMINTR(state[1], 18, 3) | _BITNUMINTR(state[0], 18, 2) |
		_BITNUMINTR(state[1], 26, 1) | _BITNUMINTR(state[0], 26, 0)

	in[5] = _BITNUMINTR(state[1], 1, 7) | _BITNUMINTR(state[0], 1, 6) | _BITNUMINTR(state[1], 9, 5) |
		_BITNUMINTR(state[0], 9, 4) | _BITNUMINTR(state[1], 17, 3) | _BITNUMINTR(state[0], 17, 2) |
		_BITNUMINTR(state[1], 25, 1) | _BITNUMINTR(state[0], 25, 0)

	in[4] = _BITNUMINTR(state[1], 0, 7) | _BITNUMINTR(state[0], 0, 6) | _BITNUMINTR(state[1], 8, 5) |
		_BITNUMINTR(state[0], 8, 4) | _BITNUMINTR(state[1], 16, 3) | _BITNUMINTR(state[0], 16, 2) |
		_BITNUMINTR(state[1], 24, 1) | _BITNUMINTR(state[0], 24, 0)
}

func f(state uint32, key *[6]byte) uint32 {
	var lrgstate [6]byte
	var t1, t2 uint32

	// 扩展置换
	t1 = _BITNUMINTL(state, 31, 0) | ((state & 0xf0000000) >> 1) | _BITNUMINTL(state, 4, 5) |
		_BITNUMINTL(state, 3, 6) | ((state & 0x0f000000) >> 3) | _BITNUMINTL(state, 8, 11) |
		_BITNUMINTL(state, 7, 12) | ((state & 0x00f00000) >> 5) | _BITNUMINTL(state, 12, 17) |
		_BITNUMINTL(state, 11, 18) | ((state & 0x000f0000) >> 7) | _BITNUMINTL(state, 16, 23)

	t2 = _BITNUMINTL(state, 15, 0) | ((state & 0x0000f000) << 15) | _BITNUMINTL(state, 20, 5) |
		_BITNUMINTL(state, 19, 6) | ((state & 0x00000f00) << 13) | _BITNUMINTL(state, 24, 11) |
		_BITNUMINTL(state, 23, 12) | ((state & 0x000000f0) << 11) | _BITNUMINTL(state, 28, 17) |
		_BITNUMINTL(state, 27, 18) | ((state & 0x0000000f) << 9) | _BITNUMINTL(state, 0, 23)

	lrgstate[0] = byte((t1 >> 24) & 0x000000ff)
	lrgstate[1] = byte((t1 >> 16) & 0x000000ff)
	lrgstate[2] = byte((t1 >> 8) & 0x000000ff)
	lrgstate[3] = byte((t2 >> 24) & 0x000000ff)
	lrgstate[4] = byte((t2 >> 16) & 0x000000ff)
	lrgstate[5] = byte((t2 >> 8) & 0x000000ff)

	// 密钥异或
	lrgstate[0] ^= key[0]
	lrgstate[1] ^= key[1]
	lrgstate[2] ^= key[2]
	lrgstate[3] ^= key[3]
	lrgstate[4] ^= key[4]
	lrgstate[5] ^= key[5]

	// S-Box 置换
	state = (uint32(sbox1[_SBOXBIT(lrgstate[0]>>2)]) << 28) |
		(uint32(sbox2[_SBOXBIT(((lrgstate[0]&0x03)<<4)|(lrgstate[1]>>4))]) << 24) |
		(uint32(sbox3[_SBOXBIT(((lrgstate[1]&0x0f)<<2)|(lrgstate[2]>>6))]) << 20) |
		(uint32(sbox4[_SBOXBIT(lrgstate[2]&0x3f)]) << 16) |
		(uint32(sbox5[_SBOXBIT(lrgstate[3]>>2)]) << 12) |
		(uint32(sbox6[_SBOXBIT(((lrgstate[3]&0x03)<<4)|(lrgstate[4]>>4))]) << 8) |
		(uint32(sbox7[_SBOXBIT(((lrgstate[4]&0x0f)<<2)|(lrgstate[5]>>6))]) << 4) |
		uint32(sbox8[_SBOXBIT(lrgstate[5]&0x3f)])

	// P-Box 置换
	state = _BITNUMINTL(state, 15, 0) | _BITNUMINTL(state, 6, 1) | _BITNUMINTL(state, 19, 2) |
		_BITNUMINTL(state, 20, 3) | _BITNUMINTL(state, 28, 4) | _BITNUMINTL(state, 11, 5) |
		_BITNUMINTL(state, 27, 6) | _BITNUMINTL(state, 16, 7) | _BITNUMINTL(state, 0, 8) |
		_BITNUMINTL(state, 14, 9) | _BITNUMINTL(state, 22, 10) | _BITNUMINTL(state, 25, 11) |
		_BITNUMINTL(state, 4, 12) | _BITNUMINTL(state, 17, 13) | _BITNUMINTL(state, 30, 14) |
		_BITNUMINTL(state, 9, 15) | _BITNUMINTL(state, 1, 16) | _BITNUMINTL(state, 7, 17) |
		_BITNUMINTL(state, 23, 18) | _BITNUMINTL(state, 13, 19) | _BITNUMINTL(state, 31, 20) |
		_BITNUMINTL(state, 26, 21) | _BITNUMINTL(state, 2, 22) | _BITNUMINTL(state, 8, 23) |
		_BITNUMINTL(state, 18, 24) | _BITNUMINTL(state, 12, 25) | _BITNUMINTL(state, 29, 26) |
		_BITNUMINTL(state, 5, 27) | _BITNUMINTL(state, 21, 28) | _BITNUMINTL(state, 10, 29) |
		_BITNUMINTL(state, 3, 30) | _BITNUMINTL(state, 24, 31)

	// 返回最终状态值
	return state
}

func desKeySetup(key []byte, schedule *[16][6]byte, mode _DESMode) {
	var i, j, toGen, C, D uint32
	const keyRndShift = "\x01\x01\x02\x02\x02\x02\x02\x02\x01\x02\x02\x02\x02\x02\x02\x01"
	const keyPermC = "80( \x18\x10\b\x0091)!\x19\x11\t\x01:2*\"\x1a\x12\n\x02;3+#"
	const keyPermD = ">6.&\x1e\x16\x0e\x06=5-%\x1d\x15\r\x05<4,$\x1c\x14\f\x04\x1b\x13\v\x03"
	const keyCompression = "\r\x10\n\x17\x00\x04\x02\x1b\x0e\x05\x14\t\x16\x12\v\x03\x19\a\x0f\x06\x1a\x13\f\x01(3\x1e$.6\x1d'2, /+0&7!4-)1#\x1c\x1f"

	// 置换选择 #1（复制密钥，忽略奇偶校验位）。
	for i, j, C = 0, 31, 0; i < 28; i, j = i+1, j-1 {
		C |= _BITNUM(key, uint32(keyPermC[i]), j)
	}
	for i, j, D = 0, 31, 0; i < 28; i, j = i+1, j-1 {
		D |= _BITNUM(key, uint32(keyPermD[i]), j)
	}

	// 生成16个子密钥。
	for i = 0; i < 16; i++ {
		C = ((C << keyRndShift[i]) | (C >> (28 - keyRndShift[i]))) & 0xfffffff0
		D = ((D << keyRndShift[i]) | (D >> (28 - keyRndShift[i]))) & 0xfffffff0

		// 解密子密钥的顺序与加密子密钥相反，因此
		// 如果密钥调度用于解密，则以相反的顺序生成它们。
		if mode == _DESDecrypt {
			toGen = 15 - i
		} else { // (if mode == DES_ENCRYPT)
			toGen = i
		}
		// 初始化数组
		for j = 0; j < 6; j++ {
			schedule[toGen][j] = 0
		}
		for j = 0; j < 24; j++ {
			schedule[toGen][j/8] |= _BITNUMINTR(C, uint32(keyCompression[j]), 7-(j%8))
		}
		for ; j < 48; j++ {
			schedule[toGen][j/8] |= _BITNUMINTR(D, uint32(keyCompression[j])-27, 7-(j%8))
		}
	}
}

func desCrypt(in []byte, out []byte, key *[16][6]byte) {
	var state [2]uint32
	var idx, t uint32

	_IP(&state, in)

	for idx = 0; idx < 15; idx++ {
		t = state[1]
		state[1] = f(state[1], &key[idx]) ^ state[0]
		state[0] = t
	}
	// 手动执行最后一轮，因为它不交换位置
	state[0] = f(state[1], &key[15]) ^ state[0]

	_InvIP(&state, out)
}

func threeDesKeySetup(key []byte, schedule *[3][16][6]byte, mode _DESMode) {
	if mode == _DESEncrypt {
		desKeySetup(key[0:], &schedule[0], mode)
		desKeySetup(key[8:], &schedule[1], _DESDecrypt)
		desKeySetup(key[16:], &schedule[2], mode)
	} else { // 如果模式是DES_DECRYPT
		desKeySetup(key[16:], &schedule[0], mode)
		desKeySetup(key[8:], &schedule[1], _DESEncrypt)
		desKeySetup(key[0:], &schedule[2], mode)
	}
}

func threeDesCrypt(in []byte, out []byte, key *[3][16][6]byte) {
	desCrypt(in, out, &key[0])
	desCrypt(out, out, &key[1])
	desCrypt(out, out, &key[2])
}
