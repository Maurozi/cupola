package service

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"cupola/backend/internal/cache"
	"cupola/backend/internal/wg"
)

const (
	commanderTTL = 15 * time.Minute
	randomPoolTTL = 30 * time.Minute
	minRandomBattles = 2000
)

// CommanderProfile represents the service record banner for a player.
type CommanderProfile struct {
	AccountID    int64   `json:"accountId"`
	Nickname     string  `json:"nickname"`
	Realm        string  `json:"realm"`
	ClanTag      string  `json:"clanTag"`
	ClanName     string  `json:"clanName"`
	GlobalRating int     `json:"globalRating"`
	Battles      int     `json:"battles"`
	WinRate      float64 `json:"winRate"`
	AvgDamage    int     `json:"avgDamage"`
	MaxXP        int     `json:"maxXp"`
	MaxFrags     int     `json:"maxFrags"`
}

// CommanderGarageResponse is returned by GET /api/commander/:realm/:nickname.
type CommanderGarageResponse struct {
	Profile CommanderProfile `json:"profile"`
	Tanks   []TankItem       `json:"tanks"`
}

// CommanderService orchestrates commander lookups, telemetry, and random discovery.
type CommanderService struct {
	client         *wg.Client
	enc            *EncyclopediaService
	garageCache    *cache.Cache[string, CommanderGarageResponse]
	telemetryCache *cache.Cache[string, TelemetryResponse]
	randomPool     *cache.Cache[string, []string]
}

// NewCommanderService creates a CommanderService.
func NewCommanderService(client *wg.Client, enc *EncyclopediaService) *CommanderService {
	return &CommanderService{
		client:         client,
		enc:            enc,
		garageCache:    cache.New[string, CommanderGarageResponse](),
		telemetryCache: cache.New[string, TelemetryResponse](),
		randomPool:     cache.New[string, []string](),
	}
}

func (s *CommanderService) lookupExactAccount(ctx context.Context, realm, nickname string) (wg.AccountListItem, error) {
	items, err := s.client.SearchAccounts(ctx, realm, nickname, "exact", 1)
	if err != nil {
		return wg.AccountListItem{}, err
	}
	if len(items) == 0 || items[0].AccountID == 0 {
		return wg.AccountListItem{}, fmt.Errorf("Commander %q not found on %s", nickname, strings.ToUpper(realm))
	}
	return items[0], nil
}

// GetCommanderGarage fetches account info, played tanks, per-tank DPG, and Tankopedia metadata in parallel.
func (s *CommanderService) GetCommanderGarage(ctx context.Context, realm, nickname string) (CommanderGarageResponse, error) {
	r := wg.NormalizeRealm(realm)
	key := fmt.Sprintf("%s:%s", r, strings.ToLower(strings.TrimSpace(nickname)))
	if cached, ok := s.garageCache.Get(key); ok {
		return cached, nil
	}

	account, err := s.lookupExactAccount(ctx, r, nickname)
	if err != nil {
		return CommanderGarageResponse{}, err
	}

	var (
		infoMap   map[string]wg.AccountInfo
		vehList   []wg.AccountTankItem
		statsList []wg.TankStatItem
	)

	g, gCtx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var e error
		infoMap, e = s.client.FetchAccountInfo(gCtx, r, []int64{account.AccountID}, "")
		return e
	})
	g.Go(func() error {
		var e error
		vehList, e = s.client.FetchAccountTanks(gCtx, r, account.AccountID)
		return e
	})
	g.Go(func() error {
		var e error
		statsList, e = s.client.FetchTankStats(gCtx, r, account.AccountID)
		return e
	})

	if err := g.Wait(); err != nil {
		return CommanderGarageResponse{}, err
	}

	pData, ok := infoMap[strconv.FormatInt(account.AccountID, 10)]
	if !ok {
		return CommanderGarageResponse{}, fmt.Errorf("Unable to load service record for %s", account.Nickname)
	}

	var clanTag, clanName string
	if pData.ClanID != nil && *pData.ClanID > 0 {
		if cInfo, err := s.client.FetchClanInfo(ctx, r, *pData.ClanID); err == nil {
			clanTag = cInfo.Tag
			clanName = cInfo.Name
		}
	}

	all := pData.Statistics.All
	var winRate float64
	var avgDamage int
	if all.Battles > 0 {
		winRate = (float64(all.Wins) / float64(all.Battles)) * 100
		avgDamage = int(math.Round(float64(all.DamageDealt) / float64(all.Battles)))
	}

	profile := CommanderProfile{
		AccountID:    account.AccountID,
		Nickname:     account.Nickname,
		Realm:        r,
		ClanTag:      clanTag,
		ClanName:     clanName,
		GlobalRating: pData.GlobalRating,
		Battles:      all.Battles,
		WinRate:      winRate,
		AvgDamage:    avgDamage,
		MaxXP:        all.MaxXP,
		MaxFrags:     all.MaxFrags,
	}

	dpgByTankID := make(map[int]int, len(statsList))
	for _, st := range statsList {
		if st.TankID > 0 {
			if st.All.Battles > 0 {
				dpgByTankID[st.TankID] = int(math.Round(float64(st.All.DamageDealt) / float64(st.All.Battles)))
			} else {
				dpgByTankID[st.TankID] = 0
			}
		}
	}

	tankIDs := make([]int, 0, len(vehList))
	for _, item := range vehList {
		if item.TankID > 0 {
			tankIDs = append(tankIDs, item.TankID)
		}
	}
	metaMap := s.enc.EnsureTankMetaMap(ctx, r, tankIDs)

	tanks := make([]TankItem, 0, len(vehList))
	for _, item := range vehList {
		vBattles := item.Statistics.Battles
		vWins := item.Statistics.Wins
		var vWR float64
		if vBattles > 0 {
			vWR = (float64(vWins) / float64(vBattles)) * 100
		}

		meta, hasMeta := metaMap[item.TankID]
		if !hasMeta {
			meta = TankItem{
				ID:       fmt.Sprintf("wg_%d", item.TankID),
				TankID:   item.TankID,
				Name:     fmt.Sprintf("Vehicle #%d", item.TankID),
				Nation:   "ussr",
				Type:     "heavyTank",
				Tier:     8,
				Category: "TECH_TREE",
			}
		}

		battlesCopy := vBattles
		meta.MarkOfMastery = item.MarkOfMastery
		meta.Battles = &battlesCopy
		meta.WinRate = vWR
		meta.AvgDamage = dpgByTankID[item.TankID]
		tanks = append(tanks, meta)
	}

	res := CommanderGarageResponse{
		Profile: profile,
		Tanks:   tanks,
	}
	s.garageCache.Set(key, res, commanderTTL)
	return res, nil
}

// GetCommanderTelemetry computes career stats, weighted armor blocking, tier/class distributions, and playstyle.
func (s *CommanderService) GetCommanderTelemetry(ctx context.Context, realm, nickname string) (TelemetryResponse, error) {
	r := wg.NormalizeRealm(realm)
	key := fmt.Sprintf("%s:%s", r, strings.ToLower(strings.TrimSpace(nickname)))
	if cached, ok := s.telemetryCache.Get(key); ok {
		return cached, nil
	}

	account, err := s.lookupExactAccount(ctx, r, nickname)
	if err != nil {
		return TelemetryResponse{}, err
	}

	var (
		infoMap   map[string]wg.AccountInfo
		vehList   []wg.AccountTankItem
		statsList []wg.TankStatItem
	)

	g, gCtx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var e error
		infoMap, e = s.client.FetchAccountInfo(gCtx, r, []int64{account.AccountID}, "")
		return e
	})
	g.Go(func() error {
		var e error
		vehList, e = s.client.FetchAccountTanks(gCtx, r, account.AccountID)
		return e
	})
	g.Go(func() error {
		var e error
		statsList, e = s.client.FetchTankStats(gCtx, r, account.AccountID)
		return e
	})

	if err := g.Wait(); err != nil {
		return TelemetryResponse{}, err
	}

	pData, ok := infoMap[strconv.FormatInt(account.AccountID, 10)]
	if !ok {
		return TelemetryResponse{}, fmt.Errorf("Unable to load service record for %s", account.Nickname)
	}

	var clanTag string
	if pData.ClanID != nil && *pData.ClanID > 0 {
		if cInfo, err := s.client.FetchClanInfo(ctx, r, *pData.ClanID); err == nil {
			clanTag = cInfo.Tag
		}
	}

	all := pData.Statistics.All
	battles := all.Battles

	// Battle-weighted average damage blocked
	var weightedBlockedSum float64
	var weightedBattlesSum int
	for _, entry := range statsList {
		vb := entry.All.Battles
		if vb > 0 && !math.IsNaN(entry.All.AvgDamageBlocked) {
			weightedBlockedSum += entry.All.AvgDamageBlocked * float64(vb)
			weightedBattlesSum += vb
		}
	}
	blockedPerBattle := 0
	if weightedBattlesSum > 0 {
		blockedPerBattle = int(math.Round(weightedBlockedSum / float64(weightedBattlesSum)))
	}

	// Hydrate Tankopedia tier + type for all played tanks
	tankIDs := make([]int, 0, len(vehList))
	for _, item := range vehList {
		if item.Statistics.Battles > 0 && item.TankID > 0 {
			tankIDs = append(tankIDs, item.TankID)
		}
	}
	metaMap := s.enc.EnsureTankMetaMap(ctx, r, tankIDs)

	var tierBattles [11]int
	classBattles := map[string]int{
		"heavyTank":  0,
		"mediumTank": 0,
		"lightTank":  0,
		"AT_SPG":     0,
		"SPG":        0,
	}

	for _, item := range vehList {
		b := item.Statistics.Battles
		if b <= 0 {
			continue
		}
		meta, exists := metaMap[item.TankID]
		if !exists {
			continue
		}
		if meta.Tier >= 1 && meta.Tier <= 11 {
			tierBattles[meta.Tier-1] += b
		}
		if _, ok := classBattles[meta.Type]; ok {
			classBattles[meta.Type] += b
		}
	}

	var weightedTierSum, tierBattleCount int
	for idx, bCount := range tierBattles {
		if bCount > 0 {
			weightedTierSum += (idx + 1) * bCount
			tierBattleCount += bCount
		}
	}
	avgTierPlayed := 0.0
	if tierBattleCount > 0 {
		avgTierPlayed = float64(weightedTierSum) / float64(tierBattleCount)
	}

	safeDiv := func(num, den int) float64 {
		if den <= 0 {
			return 0
		}
		return float64(num) / float64(den)
	}

	career := CommanderTelemetry{
		AccountID:        account.AccountID,
		Nickname:         account.Nickname,
		Realm:            strings.ToUpper(r),
		ClanTag:          clanTag,
		GlobalRating:     pData.GlobalRating,
		Battles:          battles,
		WinRate:          safeDiv(all.Wins, battles) * 100,
		AvgDamage:        int(math.Round(safeDiv(all.DamageDealt, battles))),
		AvgXP:            int(math.Round(safeDiv(all.XP, battles))),
		MaxXP:            all.MaxXP,
		SurvivalRate:     safeDiv(all.SurvivedBattles, battles) * 100,
		HitRatio:         safeDiv(all.Hits, all.Shots) * 100,
		FragsPerBattle:   safeDiv(all.Frags, battles),
		SpottedPerBattle: safeDiv(all.Spotted, battles),
		BlockedPerBattle: blockedPerBattle,
		AvgTierPlayed:    avgTierPlayed,
		TierBattles:      tierBattles,
		ClassBattles:     classBattles,
	}

	recent30 := Build30DaySnapshot(career)
	res := TelemetryResponse{
		Career:      career,
		Recent30d:   recent30,
		Composite:   ComputeCompositeScore(career),
		Composite30: ComputeCompositeScore(recent30),
		Playstyle:   DiagnosePlaystyle(career),
	}
	s.telemetryCache.Set(key, res, commanderTTL)
	return res, nil
}

// FindRandomCommander returns a verified commander nickname with >= 2,000 battles.
func (s *CommanderService) FindRandomCommander(ctx context.Context, realm, exclude string) (string, error) {
	r := wg.NormalizeRealm(realm)
	excludeLower := strings.ToLower(strings.TrimSpace(exclude))

	if pool, ok := s.randomPool.Get(r); ok && len(pool) > 0 {
		var filtered []string
		for _, nick := range pool {
			if strings.ToLower(nick) != excludeLower {
				filtered = append(filtered, nick)
			}
		}
		if len(filtered) > 0 {
			return filtered[rand.Intn(len(filtered))], nil
		}
	}

	prefixes := []string{
		"pan", "tig", "leo", "mau", "sta", "com", "hun", "wol", "dar", "sha",
		"iro", "ace", "fox", "red", "blu", "kin", "max", "vik", "str", "kra",
		"storm", "tank", "steel", "eagle", "ghost", "viper", "cobra", "alpha", "nord", "pro",
	}

	for attempt := 0; attempt < 6; attempt++ {
		prefix := prefixes[rand.Intn(len(prefixes))]
		candidates, err := s.client.SearchAccounts(ctx, r, prefix, "", 100)
		if err != nil || len(candidates) == 0 {
			continue
		}

		// Shuffle candidates
		rand.Shuffle(len(candidates), func(i, j int) {
			candidates[i], candidates[j] = candidates[j], candidates[i]
		})

		sampleSize := 25
		if len(candidates) < sampleSize {
			sampleSize = len(candidates)
		}
		sample := candidates[:sampleSize]
		ids := make([]int64, 0, len(sample))
		for _, c := range sample {
			if c.AccountID > 0 {
				ids = append(ids, c.AccountID)
			}
		}
		if len(ids) == 0 {
			continue
		}

		infoMap, err := s.client.FetchAccountInfo(ctx, r, ids, "statistics.all.battles")
		if err != nil {
			continue
		}

		var qualified []string
		for _, c := range sample {
			info, ok := infoMap[strconv.FormatInt(c.AccountID, 10)]
			if ok && info.Statistics.All.Battles >= minRandomBattles && c.Nickname != "" {
				qualified = append(qualified, c.Nickname)
			}
		}

		if len(qualified) > 0 {
			s.randomPool.Set(r, qualified, randomPoolTTL)
			var filtered []string
			for _, nick := range qualified {
				if strings.ToLower(nick) != excludeLower {
					filtered = append(filtered, nick)
				}
			}
			if len(filtered) > 0 {
				return filtered[rand.Intn(len(filtered))], nil
			}
		}
	}

	return "", fmt.Errorf("Could not find a commander with at least 2,000 battles right now")
}
