package util

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// Md5 生成字符串的 Md5 哈希值
func Md5(str string) string {
	hash := md5.New()                       // 创建一个新的 MD5 哈希对象
	hash.Write([]byte(str))                 // 将输入字符串转换为字节数组并写入哈希对象
	return fmt.Sprintf("%x", hash.Sum(nil)) // 将哈希结果格式转化为十六进制字符串
}

// Rawurlencode 对字符串进行 URL 编码
func Rawurlencode(str string) string {
	encoded := url.QueryEscape(str)                 // 对字符串进行 URL 编码
	return strings.Replace(encoded, "+", "%20", -1) // 将编码后的 “+” 替换为 "%20", -1 表示替换所有匹配项
}

// UniqueId 生成一个唯一的 GUID 字符串
func UniqueId() string {
	b := make([]byte, 48) // 创建一个 48 字节的数组用于存储随机数

	// 从 crypto/rand 读取随机字节填充到数组 b 中
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "" // 如果读取随机数失败，返回空字符串
	}
	// 将随机字节数组进行 Base64 URL 安全编码， 再进行 MD5 哈希，生成唯一标识符
	return Md5(base64.URLEncoding.EncodeToString(b))
}
