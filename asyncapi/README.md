# asyncapi

[`ocppapi.json`](ocppapi.json) describes the gateway contract, the messages
between the OCPP-J gateway and the core, as an
[AsyncAPI](https://www.asyncapi.com) 3.1 document.

`make proto` generates it from
[`gateway.proto`](../proto/ocppapi/gateway/v1/gateway.proto) and from
[`base.json`](../internal/protoc-gen-asyncapi/base.json), which holds the
destinations and the keys. Do not edit it by hand.

A Go program uses package [`gateway`](../gateway). The
[website](https://evcorehq.github.io/ocppapi/queue.html) shows the same contract.
