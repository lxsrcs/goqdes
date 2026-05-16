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
	"strings"
	"unsafe"
)

// 解密并解压数据
func LyricDecode(data []byte) string {
	LyricDecode_(data)
	z, _ := zlib.NewReader(bytes.NewReader(data))
	data, _ = io.ReadAll(z)
	z.Close()
	return unsafe.String(unsafe.SliceData(data), len(data))
}

// 从 hex 解密数据
func DecryptLyrics(hs string) string {
	b := make([]byte, hex.DecodedLen(len(hs)))
	_, err := hex.Decode(b, unsafe.Slice(unsafe.StringData(hs), len(hs)))
	if err != nil {
		return ``
	}
	return LyricDecode(b)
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

type QrcInfos struct {
	QrcHeadInfo struct {
		SaveTime string `xml:"SaveTime,attr" json:"savetime"`
		Version  string `xml:"Version,attr" json:"version"`
	} `xml:"QrcHeadInfo" json:"qrcheadinfo"`
	LyricInfo struct {
		LyricCount string `xml:"LyricCount,attr" json:"lyriccount"`
		Lyric1     struct {
			LyricType    string `xml:"LyricType,attr" json:"lyrictype"`
			LyricContent string `xml:"LyricContent,attr" json:"lyriccontent"`
		} `xml:"Lyric_1" json:"lyric_1"`
	} `xml:"LyricInfo" json:"lyricinfo"`
}
