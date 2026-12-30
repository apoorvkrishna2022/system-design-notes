// Package transport is the client gateway: FIX over TCP for institutions and
// HTTP for brokers. It parses, authenticates the claimed user only by name (a
// real gateway verifies identity) and forwards. Only HTTP is rate limited here.
// No business logic.
package transport

import (
	"bufio"
	"net"
	"strconv"
	"time"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/fix"
	"prototypes/28-stock-exchange/internal/service"
)

// ServeFIX accepts connections until the listener is closed. Supported:
// NewOrderSingle (35=D) and OrderCancelRequest (35=F); replies are
// ExecutionReports (35=8) for the sender's own order.
func ServeFIX(l net.Listener, x *service.Exchange) error {
	for {
		conn, err := l.Accept()
		if err != nil {
			return err
		}
		go session(conn, x)
	}
}

func session(conn net.Conn, x *service.Exchange) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		if err := conn.SetDeadline(time.Now().Add(time.Minute)); err != nil {
			return
		}
		m, err := fix.Read(r)
		if err != nil {
			return
		}
		for _, reply := range handle(m, x) {
			if _, err := conn.Write(fix.Encode(reply)); err != nil {
				return
			}
		}
	}
}

// Tags: 11 ClOrdID, 35 MsgType, 38 OrderQty, 41 OrigOrderID, 44 Price (cents
// here), 49 SenderCompID, 54 Side (1 buy, 2 sell), 55 Symbol, 58 Text,
// 150 ExecType.
func handle(m map[int]string, x *service.Exchange) (replies [][]fix.Field) {
	num := func(tag int) int64 { n, _ := strconv.ParseInt(m[tag], 10, 64); return n }
	c := domain.Command{User: m[49], Symbol: m[55], Price: num(44), Qty: num(38), Side: domain.Side(num(54))}
	switch m[35] {
	case "D":
		c.Type = domain.NewOrder
	case "F":
		c.Type, c.OrderID = domain.CancelOrder, uint64(num(41))
	}
	report := func(execType, order string, qty, price int64, text string) {
		replies = append(replies, []fix.Field{{Tag: 35, Value: "8"}, {Tag: 11, Value: m[11]}, {Tag: 37, Value: order},
			{Tag: 150, Value: execType}, {Tag: 38, Value: strconv.FormatInt(qty, 10)},
			{Tag: 44, Value: strconv.FormatInt(price, 10)}, {Tag: 58, Value: text}})
	}
	_, events, err := x.Submit(c)
	if err != nil {
		report("8", "0", c.Qty, c.Price, err.Error())
		return
	}
	codes := map[domain.EventType]string{domain.Accepted: "0", domain.Traded: "F", domain.Cancelled: "4", domain.Rejected: "8"}
	for _, e := range events {
		report(codes[e.Type], strconv.FormatUint(e.OrderID, 10), e.Qty, e.Price, e.Reason)
	}
	return
}
