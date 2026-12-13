package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var rateLimitRedisErrors atomic.Int64

func slogRedisWarn(err error) {
	slog.Warn("redis rate limiter unavailable, failing open", "err", err)
}

// Минимальный Redis-клиент (RESP) только на stdlib: нужен не как универсальный
// клиент, а чтобы rate limiter'ы можно было разделить между репликами
// (GOST_REDIS_ADDR). Соединение открывается на каждый вызов — для частот
// проверок (единицы в секунду с инстанса) этого достаточно, а состояние
// соединения не становится разделяемым ресурсом.

type redisClient struct {
	addr     string
	username string
	password string
	db       int
}

func newRedisClient(raw string) (*redisClient, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("redis addr is empty")
	}
	if strings.HasPrefix(raw, "redis://") || strings.HasPrefix(raw, "rediss://") {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("redis url: %w", err)
		}
		if strings.HasPrefix(raw, "rediss://") {
			return nil, errors.New("rediss:// is not supported by the minimal client; use a private network or stunnel")
		}
		host := u.Host
		if host == "" {
			return nil, errors.New("redis url: missing host")
		}
		c := &redisClient{addr: host}
		if u.User != nil {
			c.username = u.User.Username()
			c.password, _ = u.User.Password()
		}
		if dbStr := strings.TrimPrefix(u.Path, "/"); dbStr != "" {
			db, err := strconv.Atoi(dbStr)
			if err != nil {
				return nil, fmt.Errorf("redis url: bad db %q", dbStr)
			}
			c.db = db
		}
		return c, nil
	}
	if !strings.Contains(raw, ":") {
		raw = net.JoinHostPort(raw, "6379")
	}
	return &redisClient{addr: raw}, nil
}

func (c *redisClient) dial(ctx context.Context) (net.Conn, *bufio.Reader, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return nil, nil, err
	}
	br := bufio.NewReader(conn)
	if err := c.setup(ctx, conn, br); err != nil {
		conn.Close()
		return nil, nil, err
	}
	return conn, br, nil
}

func (c *redisClient) setup(ctx context.Context, conn net.Conn, br *bufio.Reader) error {
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	defer conn.SetDeadline(time.Time{})
	if c.password != "" {
		var err error
		if c.username != "" && c.username != "default" {
			_, err = c.do(ctx, conn, br, "AUTH", c.username, c.password)
		} else {
			_, err = c.do(ctx, conn, br, "AUTH", c.password)
		}
		if err != nil {
			return err
		}
	}
	if c.db != 0 {
		if _, err := c.do(ctx, conn, br, "SELECT", strconv.Itoa(c.db)); err != nil {
			return err
		}
	}
	return nil
}

func (c *redisClient) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	conn, br, err := c.dial(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = c.do(ctx, conn, br, "PING")
	return err
}

// incrWindow атомарно увеличивает счётчик окна; при первом инкременте
// выставляет TTL окна.
func (c *redisClient) incrWindow(ctx context.Context, key string, window time.Duration) (int64, error) {
	conn, br, err := c.dial(ctx)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	v, err := c.do(ctx, conn, br, "INCR", key)
	if err != nil {
		return 0, err
	}
	count, ok := v.(int64)
	if !ok {
		return 0, fmt.Errorf("redis INCR: unexpected reply %T", v)
	}
	if count == 1 {
		secs := int64(window.Seconds())
		if secs < 1 {
			secs = 1
		}
		if _, err := c.do(ctx, conn, br, "EXPIRE", key, strconv.FormatInt(secs, 10)); err != nil {
			return count, err
		}
	}
	return count, nil
}

func writeRESP(w io.Writer, args ...string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(arg), arg)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func (c *redisClient) do(ctx context.Context, conn net.Conn, br *bufio.Reader, args ...string) (any, error) {
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
		defer conn.SetDeadline(time.Time{})
	}
	if err := writeRESP(conn, args...); err != nil {
		return nil, err
	}
	return readRESP(br)
}

func readRESP(br *bufio.Reader) (any, error) {
	prefix, err := br.ReadByte()
	if err != nil {
		return nil, err
	}
	line, err := readRESPLine(br)
	if err != nil {
		return nil, err
	}
	switch prefix {
	case '+':
		return line, nil
	case '-':
		return nil, errors.New("redis error: " + line)
	case ':':
		return strconv.ParseInt(line, 10, 64)
	case '$':
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, nil
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(br, buf); err != nil {
			return nil, err
		}
		return string(buf[:n]), nil
	case '*':
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, nil
		}
		items := make([]any, 0, n)
		for i := 0; i < n; i++ {
			item, err := readRESP(br)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		return items, nil
	default:
		return nil, fmt.Errorf("redis: unknown reply prefix %q", prefix)
	}
}

func readRESPLine(br *bufio.Reader) (string, error) {
	line, err := br.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// redisRateLimiter — тот же фиксированный окно-алгоритм, но счётчики общие
// для всех реплик. При недоступности Redis fail-open (доступность важнее
// идеальной защиты от абуза), ошибка пишется в лог.
type redisRateLimiter struct {
	client *redisClient
	prefix string
	max    int
	window time.Duration
}

func newRedisRateLimiter(client *redisClient, prefix string, max int, window time.Duration) *redisRateLimiter {
	if window <= 0 {
		window = time.Minute
	}
	return &redisRateLimiter{client: client, prefix: prefix, max: max, window: window}
}

func (l *redisRateLimiter) Allow(key string) bool {
	if l.max <= 0 {
		return true
	}
	if key == "" {
		key = "unknown"
	}
	secs := int64(l.window.Seconds())
	if secs < 1 {
		secs = 1
	}
	windowStart := time.Now().Unix() / secs
	redisKey := l.prefix + key + ":" + strconv.FormatInt(windowStart, 10)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	count, err := l.client.incrWindow(ctx, redisKey, l.window)
	if err != nil {
		// Не спамим лог на каждый запрос при мёртвом Redis.
		rateLimitRedisErrors.Add(1)
		if rateLimitRedisErrors.Load()%100 == 1 {
			slogRedisWarn(err)
		}
		return true
	}
	return count <= int64(l.max)
}
