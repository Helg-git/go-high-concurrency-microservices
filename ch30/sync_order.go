package ch30

// SynchronousOrder 同步下单——耦合太紧
func SynchronousOrder() {
	//	func CreateOrder(ctx context.Context, order *Order) error {
	//	    db.Create(order)          // 1. 落库
	//	    SendSMS(order.Phone)      // 2. 发短信
	//	    GiveCoupon(order.UserID)  // 3. 发优惠券
	//	    DeductStock(order.SKU)    // 4. 扣库存
	//	    AddPoints(order.UserID)   // 5. 加积分
	//	    return nil
	//	}
	//
	// 问题：短信服务挂了，下单接口跟着挂；优惠券超时，库存已扣但下单失败。
	// 解决：消息队列解耦
}

// Order 订单结构（示意）
type Order struct {
	Phone  string
	UserID string
	SKU    string
}
