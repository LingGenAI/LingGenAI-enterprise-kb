package mail

import (
	"context"
	"crypto/tls"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/jhillyerd/enmime"
)

// NewProductionClientFactory 生产 IMAP 连接工厂（供容器注册）：按配置选择 TLS/StartTLS/明文并登录。
func NewProductionClientFactory(cfg config) (Client, error) {
	return newProductionClientFactory()(cfg)
}

// newProductionClientFactory 返回连接工厂闭包。
func newProductionClientFactory() func(cfg config) (Client, error) {
	return func(cfg config) (Client, error) {
		addr := cfg.host + ":" + strconv.Itoa(cfg.port)
		var (
			c   *imapclient.Client
			err error
		)
		tlsConfig := &tls.Config{ServerName: cfg.host, MinVersion: tls.VersionTLS12}
		switch {
		case cfg.tls && cfg.port == 993:
			c, err = imapclient.DialTLS(addr, &imapclient.Options{TLSConfig: tlsConfig})
		case cfg.tls:
			c, err = imapclient.DialStartTLS(addr, &imapclient.Options{TLSConfig: tlsConfig})
		default:
			c, err = imapclient.DialInsecure(addr, nil)
		}
		if err != nil {
			return nil, fmt.Errorf("imap dial %s: %w", addr, err)
		}
		if err := c.Login(cfg.username, cfg.password).Wait(); err != nil {
			_ = c.Logout().Wait()
			return nil, fmt.Errorf("imap login: %w", err)
		}
		return &imapConn{c: c}, nil
	}
}

type imapConn struct{ c *imapclient.Client }

func (i *imapConn) Folders(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := i.c.List("", "*", nil).Collect()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(data))
	for _, d := range data {
		out = append(out, d.Mailbox)
	}
	return out, nil
}

func (i *imapConn) Select(ctx context.Context, folder string) (uint32, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	data, err := i.c.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil {
		return 0, err
	}
	return data.UIDValidity, nil
}

func (i *imapConn) searchUIDs(folder string, afterUID uint32) ([]uint32, error) {
	if _, err := i.Select(context.Background(), folder); err != nil {
		return nil, err
	}
	set := imap.UIDSet{}
	set.AddRange(imap.UID(afterUID+1), 0) // Stop=0 编码为 n:*（开放范围）
	data, err := i.c.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{set}}, nil).Wait()
	if err != nil {
		return nil, err
	}
	raw := data.AllUIDs()
	out := make([]uint32, 0, len(raw))
	for _, u := range raw {
		out = append(out, uint32(u))
	}
	return out, nil
}

func (i *imapConn) ListUIDs(ctx context.Context, folder string) ([]uint32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return i.searchUIDs(folder, 0)
}

func (i *imapConn) FetchAfter(ctx context.Context, folder string, afterUID uint32) ([]Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	uids, err := i.searchUIDs(folder, afterUID)
	if err != nil {
		return nil, err
	}
	if len(uids) == 0 {
		return nil, nil
	}
	fetchSet := imap.UIDSet{}
	for _, uid := range uids {
		fetchSet.AddNum(imap.UID(uid))
	}
	msgs, err := i.c.Fetch(fetchSet, &imap.FetchOptions{
		UID: true, Envelope: true,
		BodySection: []*imap.FetchItemBodySection{{}}, // 零值 = 整封 RFC822
	}).Collect()
	if err != nil {
		return nil, err
	}
	out := make([]Message, 0, len(msgs))
	for _, m := range msgs {
		msg, err := parseFetchBuffer(m)
		if err != nil {
			// 单封解析失败不阻塞批次：以信封信息兜底，正文留空由质量分级标记。
			msg = Message{UID: uint32(m.UID)}
			if m.Envelope != nil {
				msg.Subject = m.Envelope.Subject
				msg.Date = m.Envelope.Date
			}
		}
		out = append(out, msg)
	}
	return out, nil
}

func parseFetchBuffer(m *imapclient.FetchMessageBuffer) (Message, error) {
	msg := Message{UID: uint32(m.UID)}
	var raw []byte
	for _, section := range m.BodySection {
		raw = section.Bytes
		break
	}
	if len(raw) == 0 {
		return msg, fmt.Errorf("empty message body")
	}
	env, err := enmime.ReadEnvelope(strings.NewReader(string(raw)))
	if err != nil {
		return msg, fmt.Errorf("enmime parse: %w", err)
	}
	msg.Subject = env.GetHeader("Subject")
	msg.TextBody = env.Text
	msg.HTMLBody = env.HTML
	if t, err := env.Date(); err == nil {
		msg.Date = t
	}
	if from, err := env.AddressList("From"); err == nil && len(from) > 0 {
		msg.From = from[0].String()
	}
	if msg.Date.IsZero() && m.Envelope != nil {
		msg.Date = m.Envelope.Date
	}
	if msg.Subject == "" && m.Envelope != nil {
		msg.Subject = m.Envelope.Subject
	}
	for _, part := range env.Attachments {
		msg.Attachments = append(msg.Attachments, Attachment{
			FileName: part.FileName, MimeType: part.ContentType, Data: part.Content,
		})
	}
	return msg, nil
}

func (i *imapConn) Close() error {
	if i.c == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = ctx
	return i.c.Logout().Wait()
}
