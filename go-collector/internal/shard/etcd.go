package shard

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// EtcdCoordinator реализует Coordinator поверх etcd.
//
// Каждый узел публикует свой owner под ключом prefix+owner с привязанным
// lease (TTL).  Lease периодически продлевается (KeepAlive); при падении
// узла lease истекает и ключ удаляется автоматически — другие узлы
// замечают это через Watch и пересчитывают распределение.
type EtcdCoordinator struct {
	client  *clientv3.Client
	prefix  string
	ttl     int64
	lease   clientv3.LeaseID
	stop    context.CancelFunc

	mu      sync.Mutex
	owner   string
	updates chan Assignment
}

// NewEtcdCoordinator подключается к etcd по списку endpoint-ов и готовит
// координатор.  prefix используется для изоляции лабораторных запусков
// (например, "/lab14/collectors/").
func NewEtcdCoordinator(endpoints []string, prefix string, ttlSeconds int64) (*EtcdCoordinator, error) {
	if ttlSeconds <= 0 {
		ttlSeconds = 10
	}
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("etcd connect: %w", err)
	}
	return &EtcdCoordinator{
		client:  cli,
		prefix:  prefix,
		ttl:     ttlSeconds,
		updates: make(chan Assignment, 16),
	}, nil
}

// Join регистрирует узел и запускает фоновое отслеживание мембершипа.
func (e *EtcdCoordinator) Join(ctx context.Context, owner string) (Assignment, error) {
	leaseResp, err := e.client.Grant(ctx, e.ttl)
	if err != nil {
		return Assignment{}, fmt.Errorf("etcd grant: %w", err)
	}
	e.lease = leaseResp.ID
	key := e.prefix + owner
	if _, err := e.client.Put(ctx, key, owner, clientv3.WithLease(leaseResp.ID)); err != nil {
		return Assignment{}, fmt.Errorf("etcd put: %w", err)
	}

	keepCtx, cancel := context.WithCancel(context.Background())
	e.stop = cancel
	ka, err := e.client.KeepAlive(keepCtx, leaseResp.ID)
	if err != nil {
		cancel()
		return Assignment{}, fmt.Errorf("etcd keepalive: %w", err)
	}
	go drainKeepAlive(ka)

	e.mu.Lock()
	e.owner = owner
	e.mu.Unlock()

	a, err := e.snapshot(ctx, owner)
	if err != nil {
		return Assignment{}, err
	}

	go e.watchLoop(keepCtx)
	return a, nil
}

func (e *EtcdCoordinator) snapshot(ctx context.Context, owner string) (Assignment, error) {
	resp, err := e.client.Get(ctx, e.prefix, clientv3.WithPrefix())
	if err != nil {
		return Assignment{}, fmt.Errorf("etcd get: %w", err)
	}
	owners := make([]string, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		owners = append(owners, string(kv.Value))
	}
	sort.Strings(owners)
	for i, o := range owners {
		if o == owner {
			return Assignment{ShardID: i, Total: len(owners), Owner: owner}, nil
		}
	}
	return Assignment{ShardID: 0, Total: len(owners), Owner: owner}, nil
}

func (e *EtcdCoordinator) watchLoop(ctx context.Context) {
	wch := e.client.Watch(ctx, e.prefix, clientv3.WithPrefix())
	for range wch {
		e.mu.Lock()
		owner := e.owner
		e.mu.Unlock()
		a, err := e.snapshot(ctx, owner)
		if err != nil {
			continue
		}
		select {
		case e.updates <- a:
		default:
		}
	}
}

// Updates — канал ребалансов.
func (e *EtcdCoordinator) Updates() <-chan Assignment { return e.updates }

// Close снимает lease (что приведёт к удалению ключа) и закрывает клиент.
func (e *EtcdCoordinator) Close() error {
	if e.stop != nil {
		e.stop()
	}
	if e.lease != 0 {
		_, _ = e.client.Revoke(context.Background(), e.lease)
	}
	return e.client.Close()
}

func drainKeepAlive(ch <-chan *clientv3.LeaseKeepAliveResponse) {
	for range ch {
		// просто читаем, иначе etcd-клиент перестанет продлевать lease
	}
}
