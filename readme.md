## goqdes

- QQMusic QRC decrypt / encrypt golang module.
- pure go + cgo implementation

Thanks: https://github.com/helloplhm-qwq/pyqdes

```go
const d = "6B3F43A9...(qrc data)"
s, q := qdes.UnWrap(qdes.DecryptLyrics(d))
println("isQrc:", q)
println(s)
```
