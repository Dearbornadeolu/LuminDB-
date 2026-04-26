package cache

import (
	"sync"
	"time"

	"github.com/dearbornadeolu/lumindb/internal/domain"
)

type SchemaCache struct {
	mu       sync.RWMutex
	schemas  []domain.Schema
	tables   map[string][]domain.Table        // schema -> tables
	metadata map[string]*domain.TableMetadata // "schema.table" -> metadata
	loadedAt time.Time
	ttl      time.Duration
}

func NewSchemaCache(ttl time.Duration) *SchemaCache {
	return &SchemaCache{
		tables:   make(map[string][]domain.Table),
		metadata: make(map[string]*domain.TableMetadata),
		ttl:      ttl,
	}
}

func (c *SchemaCache) IsStale() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return time.Since(c.loadedAt) > c.ttl
}

func (c *SchemaCache) GetSchemas() []domain.Schema {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.schemas
}

func (c *SchemaCache) SetSchemas(schemas []domain.Schema) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.schemas = schemas
	c.loadedAt = time.Now()
}

func (c *SchemaCache) GetTables(schema string) ([]domain.Table, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	t, ok := c.tables[schema]
	return t, ok
}

func (c *SchemaCache) SetTables(schema string, tables []domain.Table) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tables[schema] = tables
}

func (c *SchemaCache) GetTableMetadata(schema, table string) (*domain.TableMetadata, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	m, ok := c.metadata[schema+"."+table]
	return m, ok
}

func (c *SchemaCache) SetTableMetadata(schema, table string, meta *domain.TableMetadata) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.metadata[schema+"."+table] = meta
}

func (c *SchemaCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.schemas = nil
	c.tables = make(map[string][]domain.Table)
	c.metadata = make(map[string]*domain.TableMetadata)
	c.loadedAt = time.Time{}
}
