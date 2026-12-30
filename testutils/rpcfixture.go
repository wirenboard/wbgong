package testutils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/objx"
	"github.com/wirenboard/wbgong"
)

const (
	SAMPLE_CLIENT_ID = "11111111"
)

type RpcFixture struct {
	*FakeMQTTFixture
	client     wbgong.MQTTClient
	rpc        wbgong.MQTTRPCServer
	id         uint64
	app        string
	service    string
	clientName string
}

func NewRpcFixture(t *testing.T, app, service, clientName string, rcvr any, methods ...string) (f *RpcFixture) {
	f = &RpcFixture{
		FakeMQTTFixture: NewFakeMQTTFixture(t),
		id:              1,
		app:             app,
		service:         service,
		clientName:      clientName,
	}
	f.rpc = wbgong.NewMQTTRPCServer(app, f.Broker.MakeClient(clientName))
	f.Ckf("Register()", f.rpc.Register(rcvr))
	f.client = f.Broker.MakeClient("tst")
	f.client.Start()
	f.rpc.Start()
	expect := make([]any, 0, 1+len(methods))
	expect = append(expect,
		fmt.Sprintf("Subscribe -- %s: /rpc/v1/%s/+/+/+", clientName, clientName),
	)
	for _, methodName := range methods {
		expect = append(expect, f.expectedMessage(clientName, methodName, "1", true))
	}
	f.Verify(expect...)
	f.VerifyEmpty()
	return f
}

func (f *RpcFixture) topic(parts ...string) string {
	prefixParts := make([]string, 0, 3+len(parts))
	prefixParts = append(prefixParts, "/rpc/v1", f.app, f.service)
	return strings.Join(append(prefixParts, parts...), "/")
}

func (f *RpcFixture) expectedMessage(from, subtopic, payload string, retained bool) string {
	rtn := ""
	if retained {
		rtn = ", retained"
	}
	return fmt.Sprintf("%s -> %s: [%s] (QoS 1%s)", from, f.topic(subtopic), payload, rtn)
}

func (f *RpcFixture) expectedJSONMessage(from, subtopic string, payload objx.Map, retained bool) *RecMatcher {
	rtn := ""
	if retained {
		rtn = ", retained"
	}
	rx := fmt.Sprintf(`^%s -> %s: \[(.*)\] \(QoS 1%s\)$`,
		regexp.QuoteMeta(from),
		regexp.QuoteMeta(f.topic(subtopic)),
		rtn)
	return JSONRecMatcher(payload, rx)
}

func (f *RpcFixture) TearDownRPC() {
	f.rpc.Stop()
}

func (f *RpcFixture) verifyRpcRaw(subtopic string, params, expectedResponse objx.Map) {
	replyId := strconv.FormatUint(f.id, 10)
	request := objx.Map{
		"id":     replyId,
		"params": params,
	}
	f.id++
	subtopicWithId := subtopic + "/" + SAMPLE_CLIENT_ID
	f.client.Publish(wbgong.MQTTMessage{Topic: f.topic(subtopicWithId), Payload: request.MustJSON(), QoS: 1, Retained: false})
	resp := expectedResponse.Copy()
	resp["id"] = replyId
	f.Verify(
		f.expectedJSONMessage("tst", subtopicWithId, request, false),
		f.expectedJSONMessage(f.clientName, subtopicWithId+"/reply", resp, false))
}

func (f *RpcFixture) VerifyRpc(subtopic string, params objx.Map, expectedResult any) {
	f.verifyRpcRaw(subtopic, params, objx.Map{"result": expectedResult})
}

func (f *RpcFixture) VerifyRpcError(subtopic string, param objx.Map, code int, typ, msg string) {
	f.verifyRpcRaw(
		subtopic,
		param,
		objx.Map{
			"error": objx.Map{
				"message": msg,
				"code":    code,
				"data":    typ,
			},
		},
	)
}
