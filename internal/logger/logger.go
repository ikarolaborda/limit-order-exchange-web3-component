package logger

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/segmentio/kafka-go"
)

type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
)

var levelCodes = map[Level]int{
	LevelDebug: 100,
	LevelInfo:  200,
	LevelWarn:  300,
	LevelError: 400,
}

type LogRecord struct {
	Timestamp   string                 `json:"@timestamp"`
	Level       string                 `json:"level"`
	LevelCode   int                    `json:"level_code"`
	Service     string                 `json:"service"`
	Channel     string                 `json:"channel"`
	Message     string                 `json:"message"`
	Context     map[string]interface{} `json:"context,omitempty"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
}

type Logger struct {
	writer      *kafka.Writer
	serviceName string
	topic       string
	enabled     bool
}

type Config struct {
	Brokers     []string
	Topic       string
	ServiceName string
	Enabled     bool
}

func New(cfg Config) *Logger {
	if !cfg.Enabled || len(cfg.Brokers) == 0 {
		return &Logger{
			enabled:     false,
			serviceName: cfg.ServiceName,
			topic:       cfg.Topic,
		}
	}

	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    1,
		BatchTimeout: 10 * time.Millisecond,
		Async:        true,
		ErrorLogger:  log.New(os.Stderr, "[kafka-logger] ", log.LstdFlags),
	}

	return &Logger{
		writer:      writer,
		serviceName: cfg.ServiceName,
		topic:       cfg.Topic,
		enabled:     true,
	}
}

func (l *Logger) Close() error {
	if l.writer != nil {
		return l.writer.Close()
	}
	return nil
}

func (l *Logger) Log(level Level, channel, message string, ctx map[string]interface{}, extra map[string]interface{}) {
	record := LogRecord{
		Timestamp:   time.Now().UTC().Format(time.RFC3339Nano),
		Level:       string(level),
		LevelCode:   levelCodes[level],
		Service:     l.serviceName,
		Channel:     channel,
		Message:     message,
		Context:     ctx,
		Extra:       extra,
	}

	if !l.enabled || l.writer == nil {
		// Fallback to stdout when Kafka is disabled
		data, _ := json.Marshal(record)
		log.Println(string(data))
		return
	}

	data, err := json.Marshal(record)
	if err != nil {
		log.Printf("[kafka-logger] Failed to marshal log record: %v", err)
		return
	}

	err = l.writer.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(channel),
		Value: data,
	})

	if err != nil {
		log.Printf("[kafka-logger] Failed to write to Kafka: %v", err)
	}
}

func (l *Logger) Debug(message string, ctx map[string]interface{}) {
	l.Log(LevelDebug, "app", message, ctx, nil)
}

func (l *Logger) Info(message string, ctx map[string]interface{}) {
	l.Log(LevelInfo, "app", message, ctx, nil)
}

func (l *Logger) Warn(message string, ctx map[string]interface{}) {
	l.Log(LevelWarn, "app", message, ctx, nil)
}

func (l *Logger) Error(message string, ctx map[string]interface{}) {
	l.Log(LevelError, "app", message, ctx, nil)
}

func (l *Logger) WithChannel(channel string) *ChannelLogger {
	return &ChannelLogger{
		logger:  l,
		channel: channel,
	}
}

func (l *Logger) WithExtra(extra map[string]interface{}) *ExtraLogger {
	return &ExtraLogger{
		logger: l,
		extra:  extra,
	}
}

type ChannelLogger struct {
	logger  *Logger
	channel string
}

func (c *ChannelLogger) Debug(message string, ctx map[string]interface{}) {
	c.logger.Log(LevelDebug, c.channel, message, ctx, nil)
}

func (c *ChannelLogger) Info(message string, ctx map[string]interface{}) {
	c.logger.Log(LevelInfo, c.channel, message, ctx, nil)
}

func (c *ChannelLogger) Warn(message string, ctx map[string]interface{}) {
	c.logger.Log(LevelWarn, c.channel, message, ctx, nil)
}

func (c *ChannelLogger) Error(message string, ctx map[string]interface{}) {
	c.logger.Log(LevelError, c.channel, message, ctx, nil)
}

type ExtraLogger struct {
	logger *Logger
	extra  map[string]interface{}
}

func (e *ExtraLogger) Debug(message string, ctx map[string]interface{}) {
	e.logger.Log(LevelDebug, "app", message, ctx, e.extra)
}

func (e *ExtraLogger) Info(message string, ctx map[string]interface{}) {
	e.logger.Log(LevelInfo, "app", message, ctx, e.extra)
}

func (e *ExtraLogger) Warn(message string, ctx map[string]interface{}) {
	e.logger.Log(LevelWarn, "app", message, ctx, e.extra)
}

func (e *ExtraLogger) Error(message string, ctx map[string]interface{}) {
	e.logger.Log(LevelError, "app", message, ctx, e.extra)
}
