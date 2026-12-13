package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// Мини-фейк Redis: обрабатывает ровно те команды, что шлёт redisClient.
func startFakeRedis(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mu sync.Mutex
	counters := map[string]int64{}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				br := bufio.NewReader(conn)
				for {
					v, err := readRESP(br)
					if err != nil {
						return
					}
					args, ok := v.([]any)
					if !ok || len(args) == 0 {
						fmt.Fprint(conn, "-ERR bad command\r\n")
						continue
					}
					cmd := strings.ToUpper(fmt.Sprint(args[0]))
					switch cmd {
					case "PING":
						fmt.Fprint(conn, "+PONG\r\n")
					case "AUTH", "SELECT":
						fmt.Fprint(conn, "+OK\r\n")
					case "INCR":
						key := fmt.Sprint(args[1])
						mu.Lock()
						counters[key]++
						n := counters[key]
						mu.Unlock()
						fmt.Fprintf(conn, ":%d\r\n", n)
					case "EXPIRE":
						fmt.Fprint(conn, ":1\r\n")
					default:
						fmt.Fprint(conn, "-ERR unknown command\r\n")
					}
				}
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func TestRedisRateLimiterSharedCounters(t *testing.T) {
	addr := startFakeRedis(t)
	client, err := newRedisClient(addr)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Ping(); err != nil {
		t.Fatalf("ping fake redis: %v", err)
	}
	// Два "инстанса" с общим Redis делят счётчики.
	a := newRedisRateLimiter(client, "test:", 2, time.Minute)
	b := newRedisRateLimiter(client, "test:", 2, time.Minute)
	if !a.Allow("user") || !b.Allow("user") {
		t.Fatal("первые два запроса должны проходить")
	}
	if a.Allow("user") || b.Allow("user") {
		t.Fatal("третий запрос должен отклоняться обоими инстансами")
	}
}

func TestRedisClientURLParsing(t *testing.T) {
	c, err := newRedisClient("redis://:secret@127.0.0.1:6380/2")
	if err != nil {
		t.Fatal(err)
	}
	if c.addr != "127.0.0.1:6380" || c.password != "secret" || c.db != 2 {
		t.Fatalf("bad parse: %+v", c)
	}
	c2, err := newRedisClient("127.0.0.1:6380")
	if err != nil || c2.addr != "127.0.0.1:6380" {
		t.Fatalf("bad host:port parse: %+v %v", c2, err)
	}
}
