package utils

import (
	ali_mns "github.com/aliyun/aliyun-mns-go-sdk"
	"github.com/sirupsen/logrus"
	"gitlab.richmall.com.cn/tool/infra/base"
)

func createMnsMessage(queryName string) (*ali_mns.AliMNSQueue, error) {
	maps := *base.QueueMap
	queue := maps[queryName]
	if queue == nil {
		queueManager := ali_mns.NewMNSQueueManager(*base.MNSClient)
		err := queueManager.CreateQueue(queryName, 0, 65536, 345600, 30, 0, 3)
		queue = ali_mns.NewMNSQueue(queryName, *base.MNSClient)
		if queue == nil {
			logrus.Errorf("阿里云mns创建队列失败:%+v", err)
			return nil, err
		}
		maps[queryName] = queue
	}
	return &queue, nil
}
func SendMnsMessage(queueName string, msg string, delaySeconds int) error {
	q, err := createMnsMessage(queueName)
	if err != nil {
		return err
	}
	queue := *q
	msgS := ali_mns.MessageSendRequest{
		MessageBody:  msg,
		DelaySeconds: int64(delaySeconds),
		Priority:     8}
	ret, err := queue.SendMessage(msgS)
	if err != nil {
		logrus.Errorf("阿里云mns发送失败:%s,%+v", ret.Message, err)
		return err
	}
	return nil
}

func ReceiveMnsMessage(queryName string) (*ali_mns.MessageReceiveResponse, error) {
	q, err := createMnsMessage(queryName)
	if err != nil {
		return nil, err
	}
	queue := *q
	respChan := make(chan ali_mns.MessageReceiveResponse)
	errChan := make(chan error)
	queue.ReceiveMessage(respChan, errChan)
	select {
	case resp := <-respChan:
		return &resp, nil
	case err := <-errChan:
		if err != nil && !ali_mns.ERR_MNS_MESSAGE_NOT_EXIST.IsEqual(err) {
			logrus.Errorf("阿里云mns读取消息失败:%+v", err)
			return nil, err
		}
		return nil, err
	}
}

func DeleteMnsMessage(queryName string, receiptHandle string) error {
	if receiptHandle == "" {
		return nil
	}
	q, err := createMnsMessage(queryName)
	if err != nil {
		return err
	}
	queue := *q
	if err := queue.DeleteMessage(receiptHandle); err != nil {
		logrus.Errorf("阿里云mns删除消息失败:%+v", err)
	}
	return err
}

func ChangeMessageVisibility(queryName string, receiptHandle string, visibilityTimeout int64) error {
	if receiptHandle == "" {
		return nil
	}
	q, err := createMnsMessage(queryName)
	if err != nil {
		return err
	}
	queue := *q
	if _, err := queue.ChangeMessageVisibility(receiptHandle, visibilityTimeout); err != nil {
		logrus.Errorf("阿里云mns修改消息可见性失败:%+v", err)
	}
	return err
}
