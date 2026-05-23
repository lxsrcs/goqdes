/*
QQMusic QRC decrypt / encrypt golang module.

Thanks: https://github.com/helloplhm-qwq/pyqdes
*/
package qdes

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"encoding/xml"
	"io"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

// 注：包装结构 hex_upper(qdes(zlib(xml?(qrc):lrc)))

// 解密并解压数据
func LyricDecode(data []byte) string {
	LyricDecode_(data)
	z, _ := zlib.NewReader(bytes.NewReader(data))
	data, _ = io.ReadAll(z)
	z.Close()
	return unsafe.String(unsafe.SliceData(data), len(data))
}

// 压缩并加密数据
func LyricEncode(data string) []byte {
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	// z, _ := zlib.NewWriterLevel(&b, zlib.BestCompression)
	z.Write(unsafe.Slice(unsafe.StringData(data), len(data)))
	z.Close()
	d := b.Bytes()
	LyricEncode_(d)
	return d
}

// 从 HEX 解密数据
func DecryptLyrics(hs string) string {
	l := len(hs)
	b := make([]byte, hex.DecodedLen(l))
	_, err := hex.Decode(b, unsafe.Slice(unsafe.StringData(hs), l))
	if err != nil {
		return err.Error()
	}
	return LyricDecode(b)
}

// 加密数据到 HEX
func EncryptLyrics(content string) string {
	d := LyricEncode(content)
	l := hex.EncodedLen(len(d))
	b := make([]byte, l)
	hex.Encode(b, d)
	// ToUpper
	for i := 0; i < l; i++ {
		c := b[i]
		if 'a' <= c && c <= 'z' {
			b[i] = c - ('a' - 'A')
		}
	}
	return unsafe.String(unsafe.SliceData(b), l)
}

/*
解析 XML 数据

返回：歌词、是否为逐字 QRC
*/
func UnWrap(r string) (string, bool) {
	if r[0] == '<' {
		i1 := strings.IndexByte(r, '[')
		i2 := strings.LastIndexByte(r, '"')
		if i1 != -1 && i2 != -1 {
			return r[i1:i2], true
		}
	}
	return r, false
}

// 使用 XML 标准库解析，考虑有多个歌词的情况，但可能出现
// XML syntax error on line 18: invalid character entity & (no semicolon)
// 注：似乎 TX 原本的实现就是纯字符串拼接，没有遵守 XML 规范，所以仅供备选
func UnWrapStd(r string) (string, bool) {
	if r[0] == '<' {
		var x QrcInfos
		err := xml.Unmarshal(unsafe.Slice(unsafe.StringData(r), len(r)), &x)
		if err == nil {
			return x.LyricInfo.Lyric1.LyricContent, true
		}
	}
	return r, false
}

// 包装 QRC 到 XML
func Wrap(qrc string) string {
	const s1 = "<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<QrcInfos>\n<QrcHeadInfo SaveTime=\""
	const s2 = "\" Version=\"100\"/>\n<LyricInfo LyricCount=\"1\">\n<Lyric_1 LyricType=\"1\" LyricContent=\""
	const s3 = "\"/>\n</LyricInfo>\n</QrcInfos>"
	t := strconv.FormatInt(time.Now().UnixMilli(), 10)
	l := len(s1) + len(t) + len(s2) + len(qrc) + len(s3)
	b := make([]byte, l)
	p := copy(b, s1)
	p += copy(b[p:], t)
	p += copy(b[p:], s2)
	p += copy(b[p:], qrc)
	copy(b[p:], s3)
	return unsafe.String(unsafe.SliceData(b), l)
}

// 使用 XML 标准库包装 QRC
func WrapStd(qrc string) string {
	b, _ := xml.Marshal(&QrcInfos{
		QrcHeadInfo: struct {
			SaveTime string `xml:"SaveTime,attr" json:"saveTime"`
			Version  string `xml:"Version,attr" json:"version"`
		}{
			SaveTime: strconv.FormatInt(time.Now().UnixMilli(), 10),
			Version:  `100`,
		},
		LyricInfo: struct {
			LyricCount string `xml:"LyricCount,attr" json:"lyricCount"`
			Lyric1     struct {
				LyricType    string `xml:"LyricType,attr" json:"lyricType"`
				LyricContent string `xml:"LyricContent,attr" json:"lyricContent"`
			} `xml:"Lyric_1" json:"lyric_1"`
		}{
			LyricCount: `1`,
			Lyric1: struct {
				LyricType    string `xml:"LyricType,attr" json:"lyricType"`
				LyricContent string `xml:"LyricContent,attr" json:"lyricContent"`
			}{
				LyricType:    `1`,
				LyricContent: qrc,
			},
		},
	})
	return unsafe.String(unsafe.SliceData(b), len(b))
}

type QrcInfos struct {
	QrcHeadInfo struct {
		SaveTime string `xml:"SaveTime,attr" json:"saveTime"`
		Version  string `xml:"Version,attr" json:"version"`
	} `xml:"QrcHeadInfo" json:"qrcHeadInfo"`
	LyricInfo struct {
		LyricCount string `xml:"LyricCount,attr" json:"lyricCount"`
		Lyric1     struct {
			LyricType    string `xml:"LyricType,attr" json:"lyricType"`
			LyricContent string `xml:"LyricContent,attr" json:"lyricContent"`
		} `xml:"Lyric_1" json:"lyric_1"`
	} `xml:"LyricInfo" json:"lyricInfo"`
}
