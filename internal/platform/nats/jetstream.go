package nats

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"time"
	"todo-service/internal/platform/config"
	"todo-service/internal/platform/logger"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type jetStream struct {
	js jetstream.JetStream
}

func NewJetStream(cfg config.Nats) *jetStream {
	nc, err := nats.Connect(cfg.URL)
	if err != nil {
		log.Fatalf("failed to connect to NATS: %v", err)
	}
	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatalf("failed to get JetStream context: %v", err)
	}

	return &jetStream{js: js}
}

func (j *jetStream) Publish(ctx context.Context, subject string, data []byte) error {
	_, err := j.js.Publish(ctx, subject, data)
	return err
}

func (j *jetStream) Subscribe(ctx context.Context, log *slog.Logger, stream, durable, subject string, handler jetstream.MessageHandler) (jetstream.ConsumeContext, error) {
	cons, err := j.js.CreateOrUpdateConsumer(ctx, stream, jetstream.ConsumerConfig{
		Durable:       durable,
		FilterSubject: subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Error("failed to create or update consumer", "error", err)
		return nil, err
	}

	consumeCtx, err := cons.Consume(func(msg jetstream.Msg) {
		log.Debug("received message", "subject", msg.Subject, "stream", stream, "durable", durable)
		handler(msg)
	})
	if err != nil {
		log.Error("failed to subscribe to subject", "error", err)
		return nil, err
	}

	return consumeCtx, nil
}

func (j *jetStream) Close() {
	j.js.Conn().Close()
}

func (j *jetStream) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	acc, err := j.js.AccountInfo(ctx)
	logger.Debug(ctx, "pinging NATS JetStream", "account", acc, "error", err)
	if err != nil {
		if errors.Is(err, jetstream.ErrJetStreamNotEnabled) {
			return errors.New("NATS is connected, but JetStream is disabled on the server")
		}
		if errors.Is(err, jetstream.ErrJetStreamNotEnabledForAccount) {
			return errors.New("JetStream is not enabled for your NATS account")
		}
		return err
	}
	return nil
}

func (j *jetStream) JetStream() jetstream.JetStream {
	return j.js
}
