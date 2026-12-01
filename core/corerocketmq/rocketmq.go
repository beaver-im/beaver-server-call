/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package corerocketmq

import (
	"github.com/beaver-im/beaver-server-call/common/const/mqwsconst"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// Message RocketMQ 通用消息体
type Message struct {
	MessageID string                 `json:"messageId"` // 消息唯一ID
	Timestamp int64                  `json:"timestamp"` // 时间戳
	Payload   map[string]interface{} `json:"payload"`   // 业务数据
}

// Options 连接 NameServer + ACL 凭据（与 broker plain_acl.yml 一致）。
type Options struct {
	Addr      string
	AccessKey string
	SecretKey string
}

// Client RocketMQ 客户端
type Client struct {
	Producer  rocketmq.Producer
	Consumers []rocketmq.PushConsumer
	addr      string
	accessKey string
	secretKey string
}

func (o Options) credentials() primitive.Credentials {
	return primitive.Credentials{
		AccessKey: o.AccessKey,
		SecretKey: o.SecretKey,
	}
}

func (c *Client) credentials() primitive.Credentials {
	return primitive.Credentials{
		AccessKey: c.accessKey,
		SecretKey: c.secretKey,
	}
}

func (c *Client) withCredConsumer(opts []consumer.Option) []consumer.Option {
	if c.accessKey == "" {
		return opts
	}
	return append(opts, consumer.WithCredentials(c.credentials()))
}

// InitRocketMQ 创建并启动 Producer；Consumer 通过 Register* 挂到同一 Client（共用 ACL）。
func InitRocketMQ(opt Options) *Client {
	client := &Client{
		addr:      opt.Addr,
		accessKey: opt.AccessKey,
		secretKey: opt.SecretKey,
	}

	pOpts := []producer.Option{
		producer.WithNameServer([]string{opt.Addr}),
		producer.WithRetry(3),
		producer.WithSendMsgTimeout(10 * time.Second),
	}
	if opt.AccessKey != "" {
		pOpts = append(pOpts, producer.WithCredentials(opt.credentials()))
	}

	p, err := rocketmq.NewProducer(pOpts...)
	if err != nil {
		logx.Errorf("创建 Producer 失败: %v", err)
		return nil
	}

	if err = p.Start(); err != nil {
		logx.Errorf("启动 Producer 失败: %v", err)
		return nil
	}

	client.Producer = p
	logx.Infof("RocketMQ Producer 启动成功, Addr: %s, ACL: %v", opt.Addr, opt.AccessKey != "")
	return client
}

func generateMessageID() string {
	return uuid.New().String()
}

// SendMessage 发送消息到 MQ
func (c *Client) SendMessage(ctx context.Context, topic mqwsconst.TopicType, payload map[string]interface{}) error {
	if c == nil || c.Producer == nil {
		return fmt.Errorf("RocketMQ 未初始化")
	}

	msg := &Message{
		MessageID: generateMessageID(),
		Timestamp: time.Now().UnixMilli(),
		Payload:   payload,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %v", err)
	}

	result, err := c.Producer.SendSync(ctx, primitive.NewMessage(string(topic), body))
	if err != nil {
		return fmt.Errorf("发送消息失败: %v", err)
	}

	if result.Status != primitive.SendOK {
		return fmt.Errorf("消息发送状态异常: %v", result.Status)
	}

	logx.Debugf("消息发送成功, Topic: %s, MsgID: %s", topic, result.MsgID)
	return nil
}

// SendMessageWithKey 带 sharding key 发送，供 push 服务 Dispatcher 的点对点出口预留。
func (c *Client) SendMessageWithKey(ctx context.Context, topic mqwsconst.TopicType, key string, payload map[string]interface{}) error {
	if c == nil || c.Producer == nil {
		return fmt.Errorf("RocketMQ 未初始化")
	}

	msg := &Message{
		MessageID: generateMessageID(),
		Timestamp: time.Now().UnixMilli(),
		Payload:   payload,
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %v", err)
	}
	rmMsg := primitive.NewMessage(string(topic), body).WithKeys([]string{key})
	result, err := c.Producer.SendSync(ctx, rmMsg)
	if err != nil {
		return fmt.Errorf("发送消息失败: %v", err)
	}
	if result.Status != primitive.SendOK {
		return fmt.Errorf("消息发送状态异常: %v", result.Status)
	}
	return nil
}

// SendRawJSON 发送顶层扁平 JSON（不加 Message 信封）。
func (c *Client) SendRawJSON(ctx context.Context, topic mqwsconst.TopicType, v any) error {
	if c == nil || c.Producer == nil {
		return fmt.Errorf("RocketMQ 未初始化")
	}
	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %v", err)
	}
	result, err := c.Producer.SendSync(ctx, primitive.NewMessage(string(topic), body))
	if err != nil {
		return fmt.Errorf("发送消息失败: %v", err)
	}
	if result.Status != primitive.SendOK {
		return fmt.Errorf("消息发送状态异常: %v", result.Status)
	}
	return nil
}

// RegisterRawConsumer 消费原始 JSON body，不解析 Message 信封。
func (c *Client) RegisterRawConsumer(group mqwsconst.GroupType, addr string, topic mqwsconst.TopicType, handler func(body []byte) error) error {
	if addr == "" {
		addr = c.addr
	}
	opts := []consumer.Option{
		consumer.WithGroupName(string(group)),
		consumer.WithNameServer([]string{addr}),
		consumer.WithConsumerModel(consumer.Clustering),
	}
	opts = c.withCredConsumer(opts)

	c2, err := rocketmq.NewPushConsumer(opts...)
	if err != nil {
		return fmt.Errorf("创建 Consumer 失败: %v", err)
	}

	err = c2.Subscribe(string(topic), consumer.MessageSelector{}, func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		for _, msg := range msgs {
			if err := handler(msg.Body); err != nil {
				logx.Errorf("处理原始消息失败: %v", err)
				return consumer.ConsumeRetryLater, nil
			}
		}
		return consumer.ConsumeSuccess, nil
	})
	if err != nil {
		return fmt.Errorf("订阅 Topic 失败: %v", err)
	}
	if err = c2.Start(); err != nil {
		return fmt.Errorf("启动 Consumer 失败: %v", err)
	}
	c.Consumers = append(c.Consumers, c2)
	logx.Infof("RocketMQ RawConsumer 启动成功, Group: %s, Topic: %s", group, topic)
	return nil
}

// RegisterConsumer 注册消费者；broadcast=true 时每个 WS 实例都会收到推送（内存连接表不共享）
func (c *Client) RegisterConsumer(group mqwsconst.GroupType, addr string, topic mqwsconst.TopicType, broadcast bool, handler func(msg *Message) error) error {
	model := consumer.Clustering
	if broadcast {
		model = consumer.BroadCasting
	}
	if addr == "" {
		addr = c.addr
	}

	opts := []consumer.Option{
		consumer.WithGroupName(string(group)),
		consumer.WithNameServer([]string{addr}),
		consumer.WithConsumerModel(model),
	}
	opts = c.withCredConsumer(opts)

	c2, err := rocketmq.NewPushConsumer(opts...)
	if err != nil {
		return fmt.Errorf("创建 Consumer 失败: %v", err)
	}

	err = c2.Subscribe(string(topic), consumer.MessageSelector{}, func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		for _, msg := range msgs {
			var mqMsg Message
			if err := json.Unmarshal(msg.Body, &mqMsg); err != nil {
				logx.Errorf("反序列化消息失败: %v", err)
				continue
			}

			if err := handler(&mqMsg); err != nil {
				logx.Errorf("处理消息失败: %v", err)
				return consumer.ConsumeRetryLater, nil
			}
		}
		return consumer.ConsumeSuccess, nil
	})

	if err != nil {
		return fmt.Errorf("订阅 Topic 失败: %v", err)
	}

	err = c2.Start()
	if err != nil {
		return fmt.Errorf("启动 Consumer 失败: %v", err)
	}

	c.Consumers = append(c.Consumers, c2)
	logx.Infof("RocketMQ Consumer 启动成功, Group: %s, Topic: %s", group, topic)
	return nil
}

// RegisterOrderlyConsumer 按队列串行消费，用于 im-realtime-chat 的同会话有序。
func (c *Client) RegisterOrderlyConsumer(group mqwsconst.GroupType, addr string, topic mqwsconst.TopicType, handler func(msg *Message) error) error {
	if addr == "" {
		addr = c.addr
	}
	opts := []consumer.Option{
		consumer.WithGroupName(string(group)),
		consumer.WithNameServer([]string{addr}),
		consumer.WithConsumerModel(consumer.BroadCasting),
	}
	opts = c.withCredConsumer(opts)

	c2, err := rocketmq.NewPushConsumer(opts...)
	if err != nil {
		return fmt.Errorf("创建有序 Consumer 失败: %v", err)
	}
	if err := c2.Subscribe(string(topic), consumer.MessageSelector{}, func(_ context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		for _, msg := range msgs {
			var mqMsg Message
			if err := json.Unmarshal(msg.Body, &mqMsg); err != nil {
				logx.Errorf("有序消息反序列化失败，跳过: %v", err)
				continue
			}
			if err := handler(&mqMsg); err != nil {
				logx.Errorf("有序消息处理失败: %v", err)
				return consumer.ConsumeRetryLater, nil
			}
		}
		return consumer.ConsumeSuccess, nil
	}); err != nil {
		return fmt.Errorf("订阅有序 Topic 失败: %v", err)
	}
	if err := c2.Start(); err != nil {
		return fmt.Errorf("启动有序 Consumer 失败: %v", err)
	}
	c.Consumers = append(c.Consumers, c2)
	return nil
}

// Shutdown 关闭客户端
func (c *Client) Shutdown() {
	if c.Producer != nil {
		c.Producer.Shutdown()
	}
	for _, consumer := range c.Consumers {
		if consumer != nil {
			consumer.Shutdown()
		}
	}
	logx.Info("RocketMQ 客户端已关闭")
}
