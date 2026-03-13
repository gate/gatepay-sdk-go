package payment

import (
	"context"
	"github.com/gate/gatepay-sdk-go/core"
	"github.com/gate/gatepay-sdk-go/core/stringutillib"
	"github.com/shopspring/decimal"
	"log"
	"testing"
)

func TestGetOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := OperateOrderRequest{PrepayID: "order-id", MerchantTradeNo: "merchant-trade-no"}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.GetOrder(ctx, req)
	if err != nil {
		log.Printf("call GetAddressChains err:%s", err)
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleGetOrder() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := OperateOrderRequest{PrepayID: "order-id", MerchantTradeNo: "merchant-trade-no"}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.GetOrder(ctx, req)
	if err != nil {
		log.Printf("call GetAddressChains err:%s", err)
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func TestOrderList(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := BalanceHistoryListReq{
		StartTime: 1760514000000,
		EndTime:   1760514000000 + 6000000,
		Currency:  "USDT",
		Count:     3,
		Page:      1,
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.GetOrderList(ctx, req)
	if err != nil {
		log.Printf("call GetAddressChains err:%s", err)
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleOrderList() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := BalanceHistoryListReq{
		StartTime: 1746758276000,
		EndTime:   1746772913000,
		Count:     3,
		Page:      1,
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.GetOrderList(ctx, req)
	if err != nil {
		log.Printf("call GetAddressChains err:%s", err)
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/order/query
func TestOrderQuery(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := OperateOrderRequest{PrepayID: "order-id"}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.GetOrder(ctx, req)
	if err != nil {
		log.Printf("call QueryAddressOrder err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/order
func TestCreateOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := CreateOrderRequest{
		MerchantTradeNo: "merchant-trade-no",
		OrderExpireTime: 1761714000000,
		OrderAmount:     decimal.NewFromInt(1),
		Currency:        "USDT",
		CancelURL:       "cancel-url",
		ChannelId:       "channel-id",

		Goods: GoodsRequest{
			GoodsDetail: "goods",
			GoodsName:   "goods",
		},
		MerchantUserId: 0,
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CreateOrder(ctx, req)
	if err != nil {
		log.Printf("call TestCreateOrder err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleCreateOrder() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := CreateOrderRequest{
		MerchantTradeNo: "merchant-trade-no",
		OrderExpireTime: 1753439448000,
		OrderAmount:     decimal.NewFromInt(1),
		Currency:        "USDT",
		CancelURL:       "cancel-url",
		ChannelId:       "channel-id",

		Goods: GoodsRequest{
			GoodsDetail: "goods",
			GoodsName:   "goods",
		},
		MerchantUserId: 0,
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CreateOrder(ctx, req)
	if err != nil {
		log.Printf("call TestCreateOrder err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/order/close
func TestCloseOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := OperateOrderRequest{
		PrepayID:        "order-id",
		MerchantTradeNo: "merchant-trade-no",
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CloseOrder(ctx, req)
	if err != nil {
		log.Printf("call CloseOrder err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/order/refund/query
func TestRefundQuery(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := QueryRefundRequest{RefundRequestID: "request-id"}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.QueryRefund(ctx, req)
	if err != nil {
		log.Printf("call TestRefundQuery err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleRefundQuery() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := QueryRefundRequest{RefundRequestID: "request-id"}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.QueryRefund(ctx, req)
	if err != nil {
		log.Printf("call TestRefundQuery err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/order/refund
func TestCreateRefundOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := CreateRefundRequest{
		RefundRequestID: "request-id",
		PrepayID:        "order-id",
		RefundAmount:    decimal.NewFromInt(1),
		RefundReason:    "abc",
		RefundGateId:    "",
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CreateRefundOder(ctx, req)
	if err != nil {
		log.Printf("call CreateAddress err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/batch/transfer
func TestBatchTransferOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := BatchTransfer{
		BatchId:         "batch-id",
		MerchantID:      "merchant-id",
		MerchantBatchNo: "merchant-trade-no",
		Currency:        "GT",
		Name:            "batch-transfer",
		Description:     "batch-transfer",
		BizScene:        BizDirectTransfer,
		OrderList: []*BatchOrderList{
			{
				UserId: 0,
				Amount: "1.33",
			},
		},
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CreateTransfer(ctx, req)
	if err != nil {
		log.Printf("call CreateAddress err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleBatchTransferOrder() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := BatchTransfer{
		MerchantID:      "merchant-id",
		MerchantBatchNo: "merchant-batch-no",
		Currency:        "GT",
		Name:            "batch-transfer",
		Description:     "batch-transfer",
		BizScene:        BizSceneType(BizRewards),
		OrderList: []*BatchOrderList{
			{
				UserId: 0,
				Amount: "1.33",
			},
		},
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CreateTransfer(ctx, req)
	if err != nil {
		log.Printf("call CreateAddress err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/batch/transfer/query
func TestTransferOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := BatchTransferQueryReq{
		BatchId:         "batch-id",
		MerchantBatchNo: "merchant-batch-no",
		Status:          "ALL",
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.BatchTransferQuery(ctx, req)
	if err != nil {
		log.Printf("call CreateAddress err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleTransferOrder() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := BatchTransferQueryReq{
		BatchId:         "batch-id",
		MerchantBatchNo: "merchant-batch-no",
		Status:          "ALL",
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.BatchTransferQuery(ctx, req)
	if err != nil {
		log.Printf("call CreateAddress err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/transactions/native
func TestNativeOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := CreateOrderRequest{
		MerchantTradeNo: "merchant-trade-no",
		OrderExpireTime: 1761717600000,
		OrderAmount:     decimal.NewFromInt(1),
		Currency:        "USDT",
		CancelURL:       "cancel-url",
		ChannelId:       "channel-id",

		Env: EnvRequest{
			TerminalType: "APP",
		},
		Goods: GoodsRequest{
			GoodsDetail: "goods",
			GoodsName:   "goods",
		},
		Chain:          "ETH",
		FullCurrType:   "USDT_ETH",
		MerchantUserId: 0,
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CreateNativeOrder(ctx, req)
	if err != nil {
		log.Printf("call CreateAddress err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleNativeOrder() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new wechat pay client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := CreateOrderRequest{
		MerchantTradeNo: "merchant-trade-no",
		OrderExpireTime: 1753443048000,
		OrderAmount:     decimal.NewFromInt(1),
		Currency:        "USDT",
		CancelURL:       "cancel-url",
		ChannelId:       "channel-id",

		Env: EnvRequest{
			TerminalType: "APP",
		},
		Goods: GoodsRequest{
			GoodsDetail: "goods",
			GoodsName:   "goods",
		},
		Chain:          "ETH",
		FullCurrType:   "USDT_ETH",
		MerchantUserId: 0,
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	resp, result, err := service.CreateNativeOrder(ctx, req)
	if err != nil {
		log.Printf("call CreateAddress err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v2/pay/order/query
func TestOrderQueryV2(t *testing.T) {
	cfg := core.NewConfig().WithEndpoint(core.DefaultEndpoint)
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}
	req := QueryOrderReqV2{MerchantTradeNo: "merchant-trade-no", PrepayID: "order-id"}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.QueryOrderV2(ctx, req)
	if err != nil {
		log.Printf("call TestOrderQueryV2 err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/verify X402验证接口
func TestX402Verify(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new x402 verify client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := X402VerifyRequest{
		MerchantTradeNo: "MERCHANT20240312001",
		PrepayId:        "70744626851610624",
		PaymentPayload: &PaymentPayload{
			Accepted: &AcceptedPayload{
				Network: "eip155:8453",
			},
			Payload: &PayloadDetail{
				Authorization: &Authorization{
					To:    "0x1234567890123456789012345678901234567890",
					Value: "1000000000000000000", // 1 ETH in wei
				},
			},
		},
		PaymentRequirements: &PaymentRequirements{
			Network: "eip155:8453",
			Amount:  "1000000000000000000",
			Asset:   "0x...",
			PayTo:   "0x1234567890123456789012345678901234567890",
		},
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.X402Verify(ctx, req)
	if err != nil {
		log.Printf("call X402Verify err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
		if resp != nil {
			log.Printf("isValid=%v, invalidReason=%s, payer=%s",
				resp.IsValid, resp.InvalidReason, resp.Payer)
		}
	}
}

func ExampleX402Verify() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new x402 verify client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := X402VerifyRequest{
		MerchantTradeNo: "MERCHANT20240312001",
		PaymentPayload: &PaymentPayload{
			Accepted: &AcceptedPayload{
				Network: "eip155:8453",
			},
			Payload: &PayloadDetail{
				Authorization: &Authorization{
					To:    "0x1234567890123456789012345678901234567890",
					Value: "1000000000000000000",
				},
			},
		},
		PaymentRequirements: &PaymentRequirements{
			Network: "eip155:8453",
			Amount:  "1000000000000000000",
			Asset:   "0x...",
			PayTo:   "0x1234567890123456789012345678901234567890",
		},
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.X402Verify(ctx, req)
	if err != nil {
		log.Printf("call X402Verify err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/settle X402结算接口
func TestX402Settle(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new x402 settle client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := X402SettleRequest{
		MerchantTradeNo: "MERCHANT20240312001",
		PrepayId:        "70744626851610624",
		PaymentPayload: &PaymentPayload{
			Accepted: &AcceptedPayload{
				Network: "eip155:8453",
			},
			Payload: &PayloadDetail{
				Authorization: &Authorization{
					To:    "0x1234567890123456789012345678901234567890",
					Value: "1000000000000000000",
				},
			},
		},
		PaymentRequirements: &PaymentRequirements{
			Network: "eip155:8453",
			Amount:  "1000000000000000000",
			Asset:   "0x...",
			PayTo:   "0x1234567890123456789012345678901234567890",
		},
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.X402Settle(ctx, req)
	if err != nil {
		log.Printf("call X402Settle err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
		if resp != nil {
			log.Printf("success=%v, transaction=%s, errorReason=%s, network=%s",
				resp.Success, resp.Transaction, resp.ErrorReason, resp.Network)
		}
	}
}

func TestX402SettleWithPrepayId(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new x402 settle client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	// 只使用 prepayId 的场景
	req := X402SettleRequest{
		PrepayId: "70744626851610624",
		PaymentPayload: &PaymentPayload{
			Accepted: &AcceptedPayload{
				Network: "eip155:8453",
			},
			Payload: &PayloadDetail{
				Authorization: &Authorization{
					To:    "0x1234567890123456789012345678901234567890",
					Value: "1000000000000000000",
				},
			},
		},
		PaymentRequirements: &PaymentRequirements{
			Network: "eip155:8453",
			Amount:  "1000000000000000000",
			Asset:   "0x...",
			PayTo:   "0x1234567890123456789012345678901234567890",
		},
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.X402Settle(ctx, req)
	if err != nil {
		log.Printf("call X402Settle err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleX402Settle() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new x402 settle client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := X402SettleRequest{
		MerchantTradeNo: "MERCHANT20240312001",
		PaymentPayload: &PaymentPayload{
			Accepted: &AcceptedPayload{
				Network: "eip155:8453",
			},
			Payload: &PayloadDetail{
				Authorization: &Authorization{
					To:    "0x1234567890123456789012345678901234567890",
					Value: "1000000000000000000",
				},
			},
		},
		PaymentRequirements: &PaymentRequirements{
			Network: "eip155:8453",
			Amount:  "1000000000000000000",
			Asset:   "0x...",
			PayTo:   "0x1234567890123456789012345678901234567890",
		},
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.X402Settle(ctx, req)
	if err != nil {
		log.Printf("call X402Settle err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/ai/address/create AI地址创建接口
func TestCreateAiAddressOrder(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new ai address create client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	// 构建请求
	req := AiAddressCreateRequest{
		MerchantTradeNo: "MERCHANT20240312001",
		Currency:        "USDT",
		OrderAmount:     decimal.NewFromFloat(100.50),
		OrderExpireTime: 1773054886414,
		PayCurrency:     "USDT",
		PayAmount:       decimal.NewFromFloat(100.50),
		Chain:           "ETH",
		FullCurrType:    "USDT_ETH",
		ReturnUrl:       "https://example.com/return",
		CancelUrl:       "https://example.com/cancel",
		MerchantUserId:  123456,
		ChannelId:       "test-channel",
		Env: &EnvRequest{
			TerminalType: "WEB",
			Scene:        "AI_PAYMENT",
		},
		Goods: &GoodsRequest{
			GoodsName:   "Test Product",
			GoodsDetail: "Test Product Description",
		},
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	// 设置商户ID（通常通过Header传递）
	req.MerchantId = 100001

	resp, result, err := service.CreateAiAddressOrder(ctx, req)
	if err != nil {
		log.Printf("call CreateAiAddressOrder err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))

		// 打印响应数据
		if resp != nil && resp.Data != nil {
			log.Printf("prepayId=%s, expireTime=%d, network=%s, asset=%s, payTo=%s, maxTimeoutSeconds=%d",
				resp.Data.PrepayId,
				resp.Data.ExpireTime,
				resp.Data.Network,
				resp.Data.Asset,
				resp.Data.PayTo,
				resp.Data.MaxTimeoutSeconds)
			if resp.Data.Chain != nil {
				log.Printf("chain=%s, address=%s, fullCurrType=%s",
					resp.Data.Chain.Chain,
					resp.Data.Chain.Address,
					resp.Data.Chain.FullCurrType)
			}
		}
	}
}

func TestCreateAiAddressOrderWithMinimalParams(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new ai address create client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	// 最小参数请求
	req := AiAddressCreateRequest{
		MerchantTradeNo: "MERCHANT20240312002",
		Currency:        "USDT",
		OrderAmount:     decimal.NewFromFloat(50.00),
		OrderExpireTime: 1773054886414,
		Chain:           "ETH",
		FullCurrType:    "USDT_ETH",
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	req.MerchantId = 100001

	resp, result, err := service.CreateAiAddressOrder(ctx, req)
	if err != nil {
		log.Printf("call CreateAiAddressOrder err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleCreateAiAddressOrder() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new ai address create client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := AiAddressCreateRequest{
		MerchantTradeNo: "MERCHANT20240312001",
		Currency:        "USDT",
		OrderAmount:     decimal.NewFromFloat(100.50),
		OrderExpireTime: 1773054886414,
		PayCurrency:     "USDT",
		PayAmount:       decimal.NewFromFloat(100.50),
		Chain:           "ETH",
		FullCurrType:    "USDT_ETH",
		ReturnUrl:       "https://example.com/return",
		MerchantUserId:  123456,
	}

	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")
	req.MerchantId = 100001

	resp, result, err := service.CreateAiAddressOrder(ctx, req)
	if err != nil {
		log.Printf("call CreateAiAddressOrder err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

// /v1/pay/ai/queryAmount 查询支付金额接口
func TestQueryAiPaymentAmount(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new ai payment amount query client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	// 查询请求
	req := AiPaymentAmountQueryRequest{
		MerchantId:  "100001",
		FromAddress: "0x1234567890123456789012345678901234567890",
		PageNum:     1,
		PageSize:    10,
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.QueryAiPaymentAmount(ctx, req)
	if err != nil {
		log.Printf("call QueryAiPaymentAmount err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))

		// 打印分页信息
		if resp != nil && resp.Data != nil {
			log.Printf("分页信息: 总记录数=%d, 当前页=%d, 每页大小=%d, 总页数=%d",
				resp.Data.Total, resp.Data.PageNum, resp.Data.PageSize, resp.Data.Pages)

			// 打印记录详情
			for i, record := range resp.Data.Records {
				log.Printf("记录[%d]: 时间=%d, 金额=%s %s, 链=%s, 订单ID=%s, 交易哈希=%s",
					i+1, record.PayTime, record.Amount, record.Currency,
					record.Chain, record.OrderId, record.TxHash)
			}
		}
	}
}

func TestQueryAiPaymentAmountWithDefaultPage(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new ai payment amount query client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	// 使用默认分页参数
	req := AiPaymentAmountQueryRequest{
		MerchantId:  "100001",
		FromAddress: "0x1234567890123456789012345678901234567890",
		// PageNum和PageSize不传，使用默认值
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.QueryAiPaymentAmount(ctx, req)
	if err != nil {
		log.Printf("call QueryAiPaymentAmount err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func TestQueryAiPaymentAmountWithoutFromAddress(t *testing.T) {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new ai payment amount query client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	// 不传 fromAddress，查询所有
	req := AiPaymentAmountQueryRequest{
		MerchantId: "100001",
		PageNum:    1,
		PageSize:   10,
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.QueryAiPaymentAmount(ctx, req)
	if err != nil {
		log.Printf("call QueryAiPaymentAmount err:%s", err.Error())
	} else {
		log.Printf("status=%d resp=%v", result.Response.StatusCode, stringutillib.ObjToJsonStr(resp))
	}
}

func ExampleQueryAiPaymentAmount() {
	cfg := core.NewConfig()
	credentials := core.NewCredentials("secret-key")
	client, err := core.NewClient(cfg, credentials)
	if err != nil {
		log.Printf("new ai payment amount query client err:%s", err)
		return
	}

	ctx := context.Background()
	service := &PayApiService{Client: client}

	req := AiPaymentAmountQueryRequest{
		MerchantId:  "100001",
		FromAddress: "0x1234567890123456789012345678901234567890",
		PageNum:     1,
		PageSize:    10,
	}
	req.AddHeader("X-GatePay-Certificate-ClientId", "client-id")

	resp, result, err := service.QueryAiPaymentAmount(ctx, req)
	if err != nil {
		log.Printf("call QueryAiPaymentAmount err:%s", err.Error())
	} else {
		log.Printf("status=%d 响应码=%s 错误信息=%s",
			result.Response.StatusCode, resp.Code, resp.ErrorMessage)

		if resp.Data != nil && len(resp.Data.Records) > 0 {
			log.Printf("查询到 %d 条支付记录", len(resp.Data.Records))
		}
	}
}
