package payment

import (
	"github.com/gate/gatepay-sdk-go/services/common"
	"github.com/shopspring/decimal"
)

type DetailStatus string

type OperateOrderRequest struct {
	common.BaseRequest
	PrepayID        string `json:"prepayId"`
	MerchantTradeNo string `json:"merchantTradeNo"`
}

type QueryOrderResponse struct {
	PrepayID        string `json:"prepayId"`
	MerchantID      int64  `json:"merchantId"`
	MerchantTradeNo string `json:"merchantTradeNo"`
	TransactionID   string `json:"transactionId"`
	GoodsName       string `json:"goodsName"`
	Currency        string `json:"currency"`
	OrderAmount     string `json:"orderAmount"`
	SurchargeAmount string `json:"surchargeAmount"`
	FiatCurrency    string `json:"fiatCurrency"`
	FiatAmount      string `json:"fiatAmount"`
	FiatRate        string `json:"fiatRate"`
	ToleranceAmount string `json:"toleranceAmount"`
	UnderpaidAmount string `json:"underpaidAmount"`
	Status          string `json:"status"`
	CreateTime      int64  `json:"createTime"`
	ExpireTime      int64  `json:"expireTime"`
	TransactTime    int64  `json:"transactTime"`
	OrderName       string `json:"order_name"`
	PayCurrency     string `json:"pay_currency"`
	PayAmount       string `json:"pay_amount"`
	ExpectCurrency  string `json:"expectCurrency,omitempty"`
	ActualCurrency  string `json:"actualCurrency,omitempty"`
	ActualAmount    string `json:"actualAmount,omitempty"`
	Rate            string `json:"rate"`
	PayChan         string `json:"channel_type"`
	PayAccount      string `json:"pay_account"`
	AppName         string `json:"appName"`
	AppLogo         string `json:"appLogo"`
	InUsdt          string `json:"inUsdt"`
	ChannelId       string `json:"channelId"`
}

type EnvRequest struct {
	TerminalType string `json:"terminalType" validator:"nonemptyString"`
	Scene        string `json:"scene" validator:"scene"`
}

type GoodsRequest struct {
	GoodsName   string `json:"goodsName"`
	GoodsDetail string `json:"goodsDetail"`
}

type CreateOrderRequest struct {
	common.BaseRequest
	MerchantTradeNo string          `json:"merchantTradeNo"`
	Currency        string          `json:"currency"`    // order_currency
	OrderAmount     decimal.Decimal `json:"orderAmount"` // order_amount default zero
	PayCurrency     string          `json:"payCurrency"` // pay_currency 非地址支付PayCurrency 在实际付款确定 ，地址支付在下单时候确定
	FiatCurrency    string          `json:"fiatCurrency"`
	FiatAmount      decimal.Decimal `json:"fiatAmount"`
	ActualCurrency  string          `json:"actualCurrency"` // merchant actual currency
	Env             EnvRequest      `json:"env"`
	Goods           GoodsRequest    `json:"goods"`
	OrderExpireTime int64           `json:"orderExpireTime"`
	ReturnURL       string          `json:"returnUrl"`
	CancelURL       string          `json:"cancelUrl"`
	MerchantUserId  int64           `json:"merchantUserId"` // userId in merchants' system
	Chain           string          `json:"chain"`
	FullCurrType    string          `json:"fullCurrType"`
	ChannelId       string          `json:"channelId"` // 客户渠道名称
}

type CreateOrderResponse struct {
	PrepayID     string `json:"prepayId"`
	TerminalType string `json:"terminalType"`
	ExpireTime   int64  `json:"expireTime"`
}

type OperateOrderResponse struct {
	Result string `json:"result"`
}

type CreateRefundRequest struct {
	common.BaseRequest
	RefundRequestID string          `json:"refundRequestId"`
	PrepayID        string          `json:"prepayId"`
	RefundAmount    decimal.Decimal `json:"refundAmount"`
	RefundReason    string          `json:"refundReason"`
	RefundGateId    string          `json:"RefundGateId"`
}

type CreateRefundResponse struct {
	RefundRequestID string `json:"refundRequestId"`
	PrepayID        string `json:"prepayId"`
	OrderAmount     string `json:"orderAmount"`
	RefundAmount    string `json:"refundAmount"`
}

type QueryRefundRequest struct {
	common.BaseRequest
	RefundRequestID string `json:"refundRequestId"`
}

type QueryRefundResponse struct {
	RefundEntry
}

type RefundEntry struct {
	RefundRequestID string `json:"refundRequestId"`
	PrepayID        string `json:"prepayId"`
	OrderAmount     string `json:"orderAmount"`
	RefundAmount    string `json:"refundAmount"`
	RefundStatus    string `json:"refundStatus"`
	ChannelId       string `json:"channelId"`
}

type BizSceneType string

const (
	BizDirectTransfer  BizSceneType = "DIRECT_TRANSFER" // 支付付款
	BizRewards                      = "REWARDS"         //奖励
	BizReimburseMent                = "REIMBURSEMENT"   //退款
	BizMerchantPayment              = "MERCHANTPAYMENT" //商户付款
	BizOthersPayment                = "OTHERSPAYMENT"   //其他支付
	BizBatchGiftCard                = "BATCHGIFTCARD"   // 批量创建礼品卡
	BizGiftExchange                 = "GIFTEXCHANGE"    // 礼品卡兑现
)

type BatchOrderList struct {
	UserId   int64  `json:"user_id"`
	Amount   string `json:"amount"`
	RewardId string
}

type BatchTransfer struct {
	common.BaseRequest
	BatchId         string            `json:"batchId"`
	MerchantBatchNo string            `json:"merchant_batch_no" query:"merchant_batch_no"`
	BizScene        BizSceneType      `json:"bizscene" query:"bizscene"`
	MerchantID      string            `json:"merchant_id"`
	ClientId        string            `json:"client_id"`
	Currency        string            `json:"currency" query:"currency"`
	Name            string            `json:"name " query:"name"`
	Description     string            `json:"description " query:"description"`
	OrderList       []*BatchOrderList `json:"batchorderList" query:"batchorderList"`
	ChannelId       string            `json:"channelId" query:"channelId"`
}

type BatchTransferResponse struct {
	MerchantBatchNo string `json:"merchant_batch_no"`
	BatchId         string `json:"batch_id"`
}

type BatchTransferQueryReq struct {
	common.BaseRequest
	BatchId         string       `json:"batch_id"`
	MerchantBatchNo string       `json:"merchant_batch_no"`
	Status          DetailStatus `json:"detail_status"`
}

type BatchTransferQueryResponse struct {
	BatchId         string                  `json:"batch_id"`
	MerchantId      int64                   `json:"merchant_id"`
	MerchantBatchNo string                  `json:"merchant_batch_no"`
	Status          string                  `json:"status"`
	Currency        string                  `json:"currency,omitempty"`
	ChannelId       string                  `json:"channel_id"`
	OrdersList      []*BatchOrderListNotify `json:"orders_list"`
}

type BatchOrderListNotify struct {
	UserId        int64  `gorm:"column:receiver_id" json:"receiver_id"`
	Amount        string `gorm:"column:amount" json:"amount"`
	Currency      string `gorm:"column:currency" json:"currency,omitempty"`
	Status        string `gorm:"column:status" json:"status"`
	RewardId      string `gorm:"column:reward_id" json:"reward_id"`
	TransactionId string `gorm:"column:transaction_id" json:"transaction_id"`
	CreateTime    int64  `gorm:"column:create_time" json:"create_time"`
	ChannelId     string `gorm:"column:channel_id" json:"channel_id"`
}

type QrOrderResponse struct {
	PrepayID     string `json:"prepayId"`
	TerminalType string `json:"terminalType"`
	ExpireTime   int64  `json:"expireTime"`
	QrContent    string `json:"qrContent"`
	Location     string `json:"location"`
}

type BalanceHistoryItem struct {
	TransactionType int    `json:"transactionType"`
	TimeType        int64  `json:"timeType"`
	StartTime       int64  `json:"startTime"`
	EndTime         int64  `json:"endTime"`
	Count           int    `json:"count"`
	Page            int    `json:"page"`
	Status          string `json:"status"`
	Currency        string `json:"currency"`
	OrderIdNo       string `json:"orderIdNo"`
	FinancialType   string `json:"financialType"`
	SortType        string `json:"sortType"`
	OrderType       int    `json:"orderType"`
	TransactID      string `json:"transactId"`
	TransactTime    int64  `json:"transactTime"`
	OrderId         string `json:"orderId"`
	MerchantTradeNo string `json:"merchantTradeNo"`
	PayAmount       string `json:"payAmount"`
	Balance         string `json:"Balance"`
	BalanceCurrency string `json:"BalanceCurrency"`
	Payer           int64  `json:"payer"`
	Buyer           string `json:"buyer"`
	FullChain       string `json:"fullChain"`
	Hash            string `json:"hash"`
	Address         string `json:"address"`
	PayChannel      string `json:"payChannel"`
	BillType        uint8  `json:"billType"`
	RefundGateId    string `json:"refund_gate_id"`
	Business        string `json:"business"`
}

type BalanceHistoryListReq struct {
	common.BaseRequest
	TransactionType int    `json:"transactionType"`
	TimeType        int64  `json:"timeType"`
	StartTime       int64  `json:"startTime"`
	EndTime         int64  `json:"endTime"`
	Count           int    `json:"count"`
	Page            int    `json:"page"`
	Status          string `json:"status"`
	Currency        string `json:"currency"`
	OrderType       int    `json:"orderType"`
	OrderIdNo       string `json:"orderIdNo"`
	FinancialType   string `json:"financialType"`
	SortType        string `json:"sortType"`
}

type BalanceHistoryListResp struct {
	MerchantId             int64                 `json:"merchant_id"`
	Total                  int64                 `json:"total"`
	HasNext                bool                  `json:"hasNext"`
	NextPage               int                   `json:"nextPage"`
	BalanceHistoryItemList []*BalanceHistoryItem `json:"balance_history_item_list"`
}

type QueryOrderReqV2 struct {
	common.BaseRequest
	// 预支付ID
	PrepayID string `json:"prepayId"`

	// 商户订单号
	MerchantTradeNo string `json:"merchantTradeNo"`
}

type QueryOrderRespV2 struct {
	// 预支付ID
	PrepayID string `json:"prepayId"`

	// 商户ID
	MerchantID int64 `json:"merchantId"`

	// 商户订单号
	MerchantTradeNo string `json:"merchantTradeNo"`

	// 交易ID
	TransactionID string `json:"transactionId"`

	// 商品名称
	GoodsName string `json:"goodsName"`

	// 货币类型
	Currency string `json:"currency"`

	// 订单金额
	OrderAmount string `json:"orderAmount"`

	// 法币币种
	FiatCurrency string `json:"fiatCurrency"`

	// 法币金额
	FiatAmount string `json:"fiatAmount"`

	// 法币汇率
	FiatRate string `json:"fiatRate"`

	// 容差金额
	ToleranceAmount string `json:"toleranceAmount"`

	// 剩余未付金额
	UnderpaidAmount string `json:"underpaidAmount"`

	// 订单状态
	Status string `json:"status"`

	// 创建时间
	CreateTime int64 `json:"createTime"`

	// 过期时间
	ExpireTime int64 `json:"expireTime"`

	// 交易时间
	TransactTime int64 `json:"transactTime"`

	// 预期货币
	ExpectCurrency string `json:"expectCurrency"`

	// 实际货币
	ActualCurrency string `json:"actualCurrency"`

	// 实际金额
	ActualAmount string `json:"actualAmount"`

	// 闪兑支付时的汇率
	Rate string `json:"rate"`

	// 应用名称
	AppName string `json:"appName"`

	// 应用Logo
	AppLogo string `json:"appLogo"`

	// 以USDT计价
	InUsdt string `json:"inUsdt"`

	// 渠道ID
	ChannelID string `json:"channelId"`

	// 订单名称
	OrderName string `json:"order_name"`

	// 支付货币
	PayCurrency string `json:"pay_currency"`

	// 支付金额
	PayAmount string `json:"pay_amount"`

	// 订单金额
	TotalFee string `json:"totalFee"`

	// 订单支付成功后返回跳转地址
	ReturnUrl string `json:"returnUrl"`

	// 商户名称
	MerchantName string `json:"merchantName"`

	// 收银台跳转链接
	Location string `json:"location"`

	// 加密后的交易Hash
	Scheme string `json:"scheme"`

	// 渠道类型
	ChannelType string `json:"channel_type"`

	// 支付账户
	PayAccount string `json:"pay_account"`

	// 白牌信息
	WhiteBrandInfo *WhiteBrandInfo `json:"whiteBrandInfo"`

	// 二维码code
	QrCode string `json:"qrcode"`

	// 交易哈希 (Web3支付相关的参数)
	TxHash string `json:"txHash"`

	// 地址 (Web3支付相关的参数)
	Address string `json:"address"`

	// 链 (Web3支付相关的参数)
	Chain string `json:"chain"`

	// 包含链名字的币种字段
	FullCurrType string `json:"fullCurrType"`

	// 付款方地址
	FromAddress string `json:"fromAddress"`

	// 链的英文展示
	ShowChainNameEn string `json:"showChainNameEn"`

	// 交易信息
	TransactionInfo *ChainTransactionInfo `json:"transaction_info"`
}

type ChainTransactionInfo struct {
	// 已完成金额
	DoneAmount string `json:"done_amount"`

	// 确认中的列表
	ConfirmingList []ConfirmItem `json:"confirming_list"`
}

type ConfirmItem struct {
	// 金额
	Amount string `json:"amount"`

	// 确认数
	Confirm int `json:"confirm"`
}

type WhiteBrandInfo struct {
	// 白牌logo
	LogoUrl string `json:"logoUrl"`

	// 白牌名称
	Brand string `json:"brand"`

	// 白牌支持的支付方式
	PayWays []string `json:"payWays"`
}

// ==================== X402 相关结构体 ====================

// X402VerifyRequest X402验证请求
type X402VerifyRequest struct {
	common.BaseRequest

	MerchantId          int64                `json:"-"`                   // 商户ID（通过Header传递）
	ClientId            string               `json:"-"`                   // 客户端ID（通过Header传递）
	MerchantTradeNo     string               `json:"merchantTradeNo"`     // 商户订单号（必传）
	PrepayId            string               `json:"prepayId,omitempty"`  // 预支付ID（后期必传）
	PaymentPayload      *PaymentPayload      `json:"paymentPayload"`      // 支付负载
	PaymentRequirements *PaymentRequirements `json:"paymentRequirements"` // 支付要求
}

// X402SettleRequest X402结算请求
type X402SettleRequest struct {
	common.BaseRequest

	MerchantId          int64                `json:"-"`                   // 商户ID（通过Header传递）
	ClientId            string               `json:"-"`                   // 客户端ID（通过Header传递）
	MerchantTradeNo     string               `json:"merchantTradeNo"`     // 商户订单号（必传）
	PrepayId            string               `json:"prepayId,omitempty"`  // 预支付ID（后期必传）
	PaymentPayload      *PaymentPayload      `json:"paymentPayload"`      // 支付负载
	PaymentRequirements *PaymentRequirements `json:"paymentRequirements"` // 支付要求
}

// X402VerifyResponse X402验证响应
type X402VerifyResponse struct {
	IsValid       bool   `json:"isValid"`       // 是否有效
	Payer         string `json:"payer"`         // 支付者
	InvalidReason string `json:"invalidReason"` // 无效原因
}

// X402SettleResponse X402结算响应
type X402SettleResponse struct {
	Success     bool   `json:"success"`     // 是否成功
	Transaction string `json:"transaction"` // 交易哈希
	Payer       string `json:"payer"`       // 支付者
	ErrorReason string `json:"errorReason"` // 错误原因
	Network     string `json:"network"`     // 网络
}

// PaymentPayload 支付负载
type PaymentPayload struct {
	Accepted *AcceptedPayload `json:"accepted"` // 接受的支付方式
	Payload  *PayloadDetail   `json:"payload"`  // 负载详情
}

// AcceptedPayload 接受的支付方式
type AcceptedPayload struct {
	Network string `json:"network"` // 网络
}

// PayloadDetail 负载详情
type PayloadDetail struct {
	Authorization *Authorization `json:"authorization"` // 授权信息
}

// Authorization 授权信息
type Authorization struct {
	To    string `json:"to"`    // 收款地址
	Value string `json:"value"` // 金额
}

// PaymentRequirements 支付要求
type PaymentRequirements struct {
	Network           string `json:"network"`           // 网络
	Amount            string `json:"amount"`            // 金额
	Asset             string `json:"asset"`             // 资产
	PayTo             string `json:"payTo"`             // 支付给
	MaxAmountRequired string `json:"maxAmountRequired"` // 最大所需金额
}

// ==================== AI地址创建相关结构体 ====================

// AiAddressCreateRequest AI地址创建请求
// 对应Java中的 ReceiptCreateOrderReq
type AiAddressCreateRequest struct {
	common.BaseRequest

	// Header参数（不参与JSON序列化）
	MerchantId int64  `json:"-"` // 商户ID（通过Header传递）
	ClientId   string `json:"-"` // 客户端ID（通过Header传递）

	// 订单基本信息
	MerchantTradeNo string          `json:"merchantTradeNo"` // 商户订单号
	Currency        string          `json:"currency"`        // 订单币种
	OrderAmount     decimal.Decimal `json:"orderAmount"`     // 订单金额
	OrderExpireTime int64           `json:"orderExpireTime"` // 订单过期时间（毫秒时间戳）

	// 支付相关
	PayCurrency    string          `json:"payCurrency,omitempty"`    // 支付币种
	PayAmount      decimal.Decimal `json:"payAmount,omitempty"`      // 支付金额
	ActualCurrency string          `json:"actualCurrency,omitempty"` // 实际结算币种

	// 用户承担手续费
	SurchargeAmount     decimal.Decimal `json:"surchargeAmount,omitempty"`     // 用户承担手续费金额
	SurchargeFiatAmount decimal.Decimal `json:"surchargeFiatAmount,omitempty"` // 用户承担手续费法币金额

	// 法币相关
	FiatCurrency string          `json:"fiatCurrency,omitempty"` // 法币币种
	FiatAmount   decimal.Decimal `json:"fiatAmount,omitempty"`   // 法币金额
	FiatChanged  bool            `json:"fiatChanged,omitempty"`  // 法币是否变更

	// 地址支付相关
	ToleranceAmount decimal.Decimal `json:"toleranceAmount,omitempty"` // 容差金额
	Chain           string          `json:"chain"`                     // 链
	Address         string          `json:"address,omitempty"`         // 地址
	FullCurrType    string          `json:"fullCurrType"`              // 完整币种类型（如 USDT_ETH）

	// 环境信息
	Env *EnvRequest `json:"env,omitempty"` // 环境信息

	// 商品信息
	Goods *GoodsRequest `json:"goods,omitempty"` // 商品信息

	// URL相关
	ReturnUrl string `json:"returnUrl,omitempty"` // 返回URL
	CancelUrl string `json:"cancelUrl,omitempty"` // 取消URL

	// 其他参数
	MerchantUserId int64  `json:"merchantUserId,omitempty"` // 商户系统用户ID
	ChannelType    string `json:"channelType,omitempty"`    // 渠道类型
	ChannelId      string `json:"channelId,omitempty"`      // 渠道ID
	PayType        string `json:"payType,omitempty"`        // 支付类型
	SourceType     string `json:"sourceType,omitempty"`     // 来源类型
	OrderType      string `json:"orderType,omitempty"`      // 订单类型
}

// AiAddressCreateResponse AI地址创建响应
// 对应Java中的 AiX402ReceiptCreateAddressOrderRes
type AiAddressCreateResponse struct {
	Code    string                       `json:"code"`           // 响应码
	Message string                       `json:"message"`        // 响应消息
	Data    *AiAddressCreateResponseData `json:"data,omitempty"` // 响应数据
}

// AiAddressCreateResponseData 响应数据
type AiAddressCreateResponseData struct {
	Scheme            string     `json:"scheme"`            // scheme
	Network           string     `json:"network"`           // 网络
	Asset             string     `json:"asset"`             // 资产
	PayTo             string     `json:"payTo"`             // 支付地址
	MaxTimeoutSeconds int64      `json:"maxTimeoutSeconds"` // 最大超时时间（秒）
	PrepayId          string     `json:"prepayId"`          // 预支付ID
	ExpireTime        int64      `json:"expireTime"`        // 过期时间
	Chain             *ChainInfo `json:"chain"`             // 链信息
}

// ChainInfo 链信息
type ChainInfo struct {
	Chain        string `json:"chain"`        // 链
	Address      string `json:"address"`      // 地址
	FullCurrType string `json:"fullCurrType"` // 完整币种类型
}

func NewChainInfo(chain, address, fullCurrType string) *ChainInfo {
	return &ChainInfo{
		Chain:        chain,
		Address:      address,
		FullCurrType: fullCurrType,
	}
}

// ==================== AI支付金额查询相关结构体 ====================

// AiPaymentAmountQueryRequest AI支付金额查询请求
type AiPaymentAmountQueryRequest struct {
	common.BaseRequest

	MerchantId  string `json:"-"`                     // 商户ID（通过Header传递）
	FromAddress string `json:"fromAddress,omitempty"` // 来源地址（选填）
	PageNum     int    `json:"pageNum,omitempty"`     // 页码，默认1
	PageSize    int    `json:"pageSize,omitempty"`    // 每页大小，默认10
}

// AiPaymentAmountQueryResponse AI支付金额查询响应
type AiPaymentAmountQueryResponse struct {
	Status       string                     `json:"status"`         // 状态 SUCCESS/FAIL
	Code         string                     `json:"code"`           // 错误码，成功时为"000000"
	ErrorMessage string                     `json:"errorMessage"`   // 错误信息
	Data         *AiPageResult[PaymentInfo] `json:"data,omitempty"` // 分页数据
}

// AiPageResult 分页结果
// 对应Java中的 AiPageResult<T>
type AiPageResult[T any] struct {
	Records  []T   `json:"records"`  // 数据记录列表
	Total    int64 `json:"total"`    // 总记录数
	PageNum  int   `json:"pageNum"`  // 当前页码
	PageSize int   `json:"pageSize"` // 每页大小
	Pages    int   `json:"pages"`    // 总页数
}

// PaymentInfo 支付信息
// 对应Java中的 PaymentInfoDTO
type PaymentInfo struct {
	PayTime      int64  `json:"payTime"`      // 支付时间（时间戳）
	Amount       string `json:"amount"`       // 金额
	Currency     string `json:"currency"`     // 币种
	Chain        string `json:"chain"`        // 链
	OrderId      string `json:"orderId"`      // 订单ID
	MerchantId   int64  `json:"merchantId"`   // 商户ID
	TxHash       string `json:"txHash"`       // 交易哈希
	FullCurrType string `json:"fullCurrType"` // 完整币种类型
}
