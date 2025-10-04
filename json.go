package tools

import (
	"bytes"
	"encoding/json"
)

func Encode(i interface{}) string {
	s, _ := json.Marshal(i)
	return string(s)
}

func EncodePrettyJSON(v interface{}) string {
	// 1. 把输入统一成 []byte rawJSON
	var raw []byte
	switch t := v.(type) {
	case []byte:
		raw = t
	case string:
		raw = []byte(t)
	default:
		// 结构体 / map 等
		raw, _ = json.Marshal(t)
	}

	// 2. 尝试解析成任意对象
	var obj interface{}
	if err := json.Unmarshal(raw, &obj); err != nil {
		// 不是合法 JSON —— 原样返回（Prompt 等场景）
		return string(raw)
	}

	// 3. 重新编码：缩进 + SetEscapeHTML(false) ⇒ 彻底去掉所有 \uXXXX
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // 不再对 < > & 做 \uXXXX
	enc.SetIndent("", "  ")  // 两空格缩进
	if err := enc.Encode(obj); err != nil {
		// 极端情况：编码失败也原样返回
		return string(raw)
	}
	return buf.String()
}
