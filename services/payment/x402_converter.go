package payment

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
)

// X402Converter X402格式转换器
type X402Converter struct{}

// X402Extra X402额外信息
type X402Extra struct {
	ExpireTime int64  `json:"expireTime"`
	Name       string `json:"name"`
	OrderId    string `json:"orderId"`
	PrepayId   string `json:"prepayId"`
	Version    string `json:"version"`
}

// X402Accepted X402接受的支付方式
type X402Accepted struct {
	Scheme            string    `json:"scheme"`
	Network           string    `json:"network"`
	Asset             string    `json:"asset"`
	Amount            string    `json:"amount"`
	PayTo             string    `json:"payTo"`
	MaxTimeoutSeconds int64     `json:"maxTimeoutSeconds"`
	Extra             X402Extra `json:"extra"`
}

// X402Authorization X402授权信息
type X402Authorization struct {
	From        string `json:"from"`
	Nonce       string `json:"nonce"`
	To          string `json:"to"`
	ValidAfter  string `json:"validAfter"`
	ValidBefore string `json:"validBefore"`
	Value       string `json:"value"`
}

// X402Payload X402负载
type X402Payload struct {
	Authorization X402Authorization `json:"authorization"`
	Signature     string            `json:"signature"`
}

// X402Resource X402资源信息
type X402Resource struct {
	URL         string `json:"url"`
	Description string `json:"description"`
	MimeType    string `json:"mimeType"`
}

// X402HeaderContent X402最终结果
type X402HeaderContent struct {
	X402Version int          `json:"x402Version"`
	Payload     X402Payload  `json:"payload"`
	Accepted    X402Accepted `json:"accepted"`
	Resource    X402Resource `json:"resource"`
}

// X402ConvertOptions 转换选项
type X402ConvertOptions struct {
	FromAddress      string // 发送方地址
	PrivateKey       string // 私钥（用于签名）
	ResourceURL      string // 资源URL
	ResourceDesc     string // 资源描述
	ResourceMimeType string // 资源MIME类型
	OrderName        string // 订单名称
	ValidAfterSec    int64  // 有效开始时间偏移（秒），默认当前时间
	ValidBeforeSec   int64  // 有效结束时间偏移（秒），默认订单过期时间
	Amount           string // 金额（从订单中获取）
	Currency         string // 币种
}

// NewX402Converter 创建X402转换器
func NewX402Converter() *X402Converter {
	return &X402Converter{}
}

// ConvertFromAiAddressCreateResponse 从AI地址创建响应转换为X402格式
func (c *X402Converter) ConvertFromAiAddressCreateResponse(
	resp *AiAddressCreateResponse,
	opts X402ConvertOptions,
) (*X402HeaderContent, error) {
	if resp == nil || resp.Data == nil {
		return nil, fmt.Errorf("响应数据为空")
	}

	data := resp.Data

	// 计算时间戳
	now := time.Now().Unix()
	validAfter := now
	if opts.ValidAfterSec > 0 {
		validAfter = now + opts.ValidAfterSec
	}

	validBefore := data.ExpireTime / 1000 // 转换为秒
	if opts.ValidBeforeSec > 0 {
		validBefore = now + opts.ValidBeforeSec
	}

	// 生成nonce（这里使用简单的时间戳+随机数，实际使用时需要更安全的生成方式）
	nonce := c.generateNonce()

	// 计算value（从金额转换，假设6位小数）
	value, err := c.amountToWei(opts.Amount, 6)
	if err != nil {
		return nil, fmt.Errorf("金额转换失败: %w", err)
	}

	// 构建授权信息
	auth := X402Authorization{
		From:        opts.FromAddress,
		Nonce:       nonce,
		To:          data.PayTo, // 使用响应中的 PayTo
		ValidAfter:  strconv.FormatInt(validAfter, 10),
		ValidBefore: strconv.FormatInt(validBefore, 10),
		Value:       value,
	}

	// 生成签名（如果有私钥）
	signature := ""
	if opts.PrivateKey != "" {
		sig, err := c.signAuthorization(auth, opts.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("签名失败: %w", err)
		}
		signature = sig
	}

	// 构建额外信息
	extra := X402Extra{
		ExpireTime: data.ExpireTime,
		Name:       opts.OrderName,
		OrderId:    c.generateOrderId(data.PrepayId),
		PrepayId:   data.PrepayId,
		Version:    "2",
	}

	// 构建资源信息
	resource := X402Resource{
		URL:         opts.ResourceURL,
		Description: opts.ResourceDesc,
		MimeType:    opts.ResourceMimeType,
	}
	if resource.MimeType == "" {
		resource.MimeType = "application/json"
	}

	// 构建最终结果
	result := &X402HeaderContent{
		X402Version: 2,
		Payload: X402Payload{
			Authorization: auth,
			Signature:     signature,
		},
		Accepted: X402Accepted{
			Scheme:            "exact",
			Network:           data.Network, // 使用响应中的 Network
			Asset:             data.Asset,   // 使用响应中的 Asset
			Amount:            value,
			PayTo:             data.PayTo,             // 使用响应中的 PayTo
			MaxTimeoutSeconds: data.MaxTimeoutSeconds, // 使用响应中的 MaxTimeoutSeconds
			Extra:             extra,
		},
		Resource: resource,
	}

	return result, nil
}

// amountToWei 将金额转换为Wei单位（最小单位）
func (c *X402Converter) amountToWei(amount string, decimals int) (string, error) {
	// 处理空值
	if amount == "" {
		return "0", nil
	}

	// 分割整数和小数部分
	parts := strings.Split(amount, ".")
	intPart := parts[0]
	decPart := ""
	if len(parts) > 1 {
		decPart = parts[1]
	}

	// 补齐小数位
	if len(decPart) > decimals {
		decPart = decPart[:decimals] // 截断多余小数位
	} else {
		decPart = decPart + strings.Repeat("0", decimals-len(decPart))
	}

	// 组合并转换为big int
	valueStr := intPart + decPart
	value := new(big.Int)
	_, ok := value.SetString(valueStr, 10)
	if !ok {
		return "", fmt.Errorf("无效的金额格式: %s", amount)
	}

	return value.String(), nil
}

// generateNonce 生成nonce值
func (c *X402Converter) generateNonce() string {
	// 使用当前时间戳和随机数生成nonce
	timestamp := time.Now().UnixNano()
	random := time.Now().UnixNano() % 10000
	nonce := fmt.Sprintf("0x%x", timestamp+random)
	return nonce
}

// generateOrderId 生成订单ID
func (c *X402Converter) generateOrderId(prepayId string) string {
	// 从prepayId生成简短的订单ID
	if len(prepayId) > 8 {
		return "ORD-" + prepayId[len(prepayId)-8:]
	}
	return "ORD-" + prepayId
}

// signAuthorization 对授权信息进行签名
func (c *X402Converter) signAuthorization(auth X402Authorization, privateKeyHex string) (string, error) {
	// 移除0x前缀
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")

	// 解析私钥
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return "", fmt.Errorf("解析私钥失败: %w", err)
	}

	// 构建签名消息
	message := fmt.Sprintf("%s%s%s%s%s%s",
		auth.From,
		auth.Nonce,
		auth.To,
		auth.ValidAfter,
		auth.ValidBefore,
		auth.Value,
	)

	// 计算哈希
	hash := crypto.Keccak256Hash([]byte(message))

	// 签名
	signature, err := crypto.Sign(hash.Bytes(), privateKey)
	if err != nil {
		return "", fmt.Errorf("签名失败: %w", err)
	}

	// 转换为16进制字符串
	return "0x" + hex.EncodeToString(signature), nil
}
