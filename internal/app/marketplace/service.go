// REQ-013: Skill 商城热门浏览、搜索与 GitHub 不可变来源校验
package marketplace

import (
	"context"
	"fmt"
	"strings"
	"time"

	appskills "github.com/oliver556/skill-king/internal/app/skills"
)

const (
	popularCacheTTL     = time.Hour
	searchCacheTTL      = 15 * time.Minute
	detailCacheTTL      = 24 * time.Hour
	catalogItemCacheTTL = 24 * time.Hour
)

type cachedCatalogItem struct {
	Item           CatalogItem `json:"item"`
	SourcePathHint string      `json:"sourcePathHint,omitempty"`
}

type CatalogAdapter interface {
	Popular(context.Context, PageRequest) (CatalogPage, error)
	Search(context.Context, string, PageRequest) (CatalogPage, error)
	FindItem(context.Context, string) (CatalogItem, error)
}

type SourceResolver interface {
	Resolve(context.Context, CatalogItem) (ResolvedSkill, error)
}

type MarketplaceDetail struct {
	Item        CatalogItem   `json:"item"`
	Resolved    ResolvedSkill `json:"resolved"`
	FetchedAt   time.Time     `json:"fetchedAt"`
	CacheStatus CacheStatus   `json:"cacheStatus"`
}

type Service struct {
	catalog  CatalogAdapter
	resolver SourceResolver
	cache    *Cache
	install  *installService
}

func NewService(catalog CatalogAdapter, resolver SourceResolver, cache *Cache) *Service {
	return &Service{catalog: catalog, resolver: resolver, cache: cache}
}

func (s *Service) Popular(ctx context.Context, request PageRequest) (CatalogPage, error) {
	request = normalizePageRequest(request)
	key := pageCacheKey(request)
	var cached CatalogPage
	record, ok := s.cache.Read("popular", key, popularCacheTTL, &cached)
	if ok && record.Fresh {
		cached.CacheStatus = CacheFresh
		return s.decoratePage(cached)
	}
	page, err := s.catalog.Popular(ctx, request)
	if err == nil {
		_ = s.cache.Write("popular", key, page)
		return s.decoratePage(page)
	}
	if ok {
		cached.CacheStatus = CacheStale
		return s.decoratePage(cached)
	}
	return CatalogPage{}, err
}

func (s *Service) Search(ctx context.Context, query string, request PageRequest) (CatalogPage, error) {
	query = strings.TrimSpace(query)
	request = normalizePageRequest(request)
	key := strings.ToLower(query) + ":" + pageCacheKey(request)
	var cached CatalogPage
	record, ok := s.cache.Read("search", key, searchCacheTTL, &cached)
	if ok && record.Fresh {
		cached.CacheStatus = CacheFresh
		return s.decoratePage(cached)
	}
	page, err := s.catalog.Search(ctx, query, request)
	if err == nil {
		_ = s.cache.Write("search", key, page)
		return s.decoratePage(page)
	}
	if ok {
		cached.CacheStatus = CacheStale
		return s.decoratePage(cached)
	}
	return CatalogPage{}, err
}

func (s *Service) Detail(ctx context.Context, itemID string) (MarketplaceDetail, error) {
	itemID = strings.TrimSpace(itemID)
	if itemID == "" {
		return MarketplaceDetail{}, fmt.Errorf("marketplace item ID is required")
	}
	var cached MarketplaceDetail
	record, ok := s.cache.Read("detail", itemID, detailCacheTTL, &cached)
	if ok && record.Fresh {
		cached.CacheStatus = CacheFresh
		return s.decorateDetail(cached)
	}
	item, err := s.findCatalogItem(ctx, itemID)
	if err == nil {
		var resolved ResolvedSkill
		resolved, err = s.resolver.Resolve(ctx, item)
		if err == nil {
			now := s.cache.now().UTC()
			detail := MarketplaceDetail{Item: item, Resolved: resolved, FetchedAt: now, CacheStatus: CacheFresh}
			_ = s.cache.Write("detail", itemID, detail)
			return s.decorateDetail(detail)
		}
	}
	if ok {
		cached.CacheStatus = CacheStale
		return s.decorateDetail(cached)
	}
	return MarketplaceDetail{}, err
}

func (s *Service) findCatalogItem(ctx context.Context, itemID string) (CatalogItem, error) {
	var cached cachedCatalogItem
	if record, ok := s.cache.Read("catalog-items", itemID, catalogItemCacheTTL, &cached); ok && record.Fresh {
		cached.Item.SourcePathHint = cached.SourcePathHint
		return cached.Item, nil
	}
	item, err := s.catalog.FindItem(ctx, itemID)
	if err != nil {
		return CatalogItem{}, err
	}
	_ = s.cache.Write("catalog-items", itemID, cachedCatalogItem{Item: item, SourcePathHint: item.SourcePathHint})
	return item, nil
}

func (s *Service) decoratePage(page CatalogPage) (CatalogPage, error) {
	for index := range page.Items {
		item, err := s.decorateItem(page.Items[index], "")
		if err != nil {
			return CatalogPage{}, err
		}
		page.Items[index] = item
	}
	return page, nil
}

func (s *Service) decorateDetail(detail MarketplaceDetail) (MarketplaceDetail, error) {
	item, err := s.decorateItem(detail.Item, detail.Resolved.SourcePath)
	if err != nil {
		return MarketplaceDetail{}, err
	}
	detail.Item = item
	return detail, nil
}

func (s *Service) decorateItem(item CatalogItem, sourcePath string) (CatalogItem, error) {
	item.InstallationStatus = InstallationInstallable
	item.LocalSkillID = ""
	item.LocalSkillState = ""
	if s.install == nil || s.install.planner == nil {
		return item, nil
	}
	installation, found, err := s.install.planner.FindMarketplaceInstallation(appskills.MarketplaceInstallLookup{
		CatalogSource: item.CatalogSource, CatalogItemID: item.ID, Repository: item.Repository, SourcePath: sourcePath,
	})
	if err != nil {
		return CatalogItem{}, err
	}
	if found {
		item.InstallationStatus = InstallationInstalled
		item.LocalSkillID = installation.SkillID
		item.LocalSkillState = installation.WorkflowState
	}
	return item, nil
}

func pageCacheKey(request PageRequest) string {
	return fmt.Sprintf("%d:%d", request.Limit, request.Offset)
}
