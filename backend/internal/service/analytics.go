package service

import (
	"math"
	"sort"
)

// CompositeScore holds the 1-99 score and S-F grade for a commander.
type CompositeScore struct {
	Score int    `json:"score"`
	Grade string `json:"grade"`
}

// CommanderTelemetry holds all aggregated metrics for Compare and Playstyle views.
type CommanderTelemetry struct {
	AccountID        int64          `json:"accountId"`
	Nickname         string         `json:"nickname"`
	Realm            string         `json:"realm"`
	ClanTag          string         `json:"clanTag"`
	GlobalRating     int            `json:"globalRating"`
	Battles          int            `json:"battles"`
	WinRate          float64        `json:"winRate"`
	AvgDamage        int            `json:"avgDamage"`
	AvgXP            int            `json:"avgXp"`
	MaxXP            int            `json:"maxXp"`
	SurvivalRate     float64        `json:"survivalRate"`
	HitRatio         float64        `json:"hitRatio"`
	FragsPerBattle   float64        `json:"fragsPerBattle"`
	SpottedPerBattle float64        `json:"spottedPerBattle"`
	BlockedPerBattle int            `json:"blockedPerBattle"`
	AvgTierPlayed    float64        `json:"avgTierPlayed"`
	TierBattles      [11]int        `json:"tierBattles"`
	ClassBattles     map[string]int `json:"classBattles"`
}

// PlaystyleArchetype describes a diagnosed combat archetype and Tier XI recommendations.
type PlaystyleArchetype struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	RoleClass  string   `json:"roleClass"`
	Summary    string   `json:"summary"`
	Strengths  []string `json:"strengths"`
	FocusAreas []string `json:"focusAreas"`
	Tier11Fits []string `json:"tier11Fits"`
}

// ClassBreakdownItem represents a vehicle class share in battles.
type ClassBreakdownItem struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Battles int    `json:"battles"`
	Pct     int    `json:"pct"`
}

// TacticalTrait represents a 0-100 tactical bar.
type TacticalTrait struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

// PlaystyleProfile is the complete diagnosed playstyle payload.
type PlaystyleProfile struct {
	Primary        PlaystyleArchetype   `json:"primary"`
	Secondary      PlaystyleArchetype   `json:"secondary"`
	Traits         []TacticalTrait      `json:"traits"`
	ClassBreakdown []ClassBreakdownItem `json:"classBreakdown"`
}

// TelemetryResponse bundles career metrics, 30-day projection, composite score, and playstyle.
type TelemetryResponse struct {
	Career      CommanderTelemetry `json:"career"`
	Recent30d   CommanderTelemetry `json:"recent30d"`
	Composite   CompositeScore     `json:"composite"`
	Composite30 CompositeScore     `json:"composite30d"`
	Playstyle   PlaystyleProfile   `json:"playstyle"`
}

var playstyleArchetypes = []PlaystyleArchetype{
	{
		ID:        "brawler",
		Title:     "Frontline brawler",
		RoleClass: "Heavy Tank",
		Summary:   "Holds key corridors, trades efficiently with armor and HP pools, and anchors close-quarters pushes.",
		Strengths: []string{
			"High armor absorption and frontline presence",
			"Consistent close-range damage trades",
			"Strong late-game survivability when holding angles",
		},
		FocusAreas: []string{
			"Avoid over-committing into crossfire without support",
			"Watch flank rotations when pushing heavy lines",
		},
		Tier11Fits: []string{"KR-1", "T803", "Taschenratte", "AT-FV230 Breaker"},
	},
	{
		ID:        "flanker",
		Title:     "Aggressive flanker",
		RoleClass: "Medium Tank",
		Summary:   "Rotates quickly to punish exposed targets, converts openings into kills, and applies map-wide pressure.",
		Strengths: []string{
			"High kill conversion and adaptable positioning",
			"Strong mid-to-late game cleanup potential",
			"Effective cross-map pressure shifts",
		},
		FocusAreas: []string{
			"Preserve HP early before taking isolated duels",
			"Track enemy reload windows during aggressive dives",
		},
		Tier11Fits: []string{"CS-67 Szakal", "AS-XX 40t", "XM69 Hacker", "Leopard 120 Verbessert"},
	},
	{
		ID:        "marksman",
		Title:     "Precision marksman",
		RoleClass: "Tank Destroyer",
		Summary:   "Delivers high shot accuracy and reliable damage from controlled sightlines while minimizing unnecessary HP loss.",
		Strengths: []string{
			"High hit ratio and disciplined gun handling",
			"Strong damage preservation across long engagements",
			"Reliable late-game sniper support",
		},
		FocusAreas: []string{
			"Relocate early when flanks collapse to stay relevant",
			"Balance long-range safety with mid-range team support",
		},
		Tier11Fits: []string{"Hirschkäfer", "Strv 107-12", "Leopard 120 Verbessert", "FV4025 Contriver"},
	},
	{
		ID:        "scout",
		Title:     "Active scout",
		RoleClass: "Light Tank",
		Summary:   "Wins early vision control, lights key targets for the team, and stays alive to swing late-game maps.",
		Strengths: []string{
			"Early spotting presence and vision control",
			"Strong survival habits and map awareness",
			"High influence on endgame light-tank sweeps",
		},
		FocusAreas: []string{
			"Avoid trading early HP for low-value shots",
			"Hold bushes calmly once initial spotting lanes are secured",
		},
		Tier11Fits: []string{"LeKpz Borkenkäfer", "Object 432U", "CS-67 Szakal", "AS-XX 40t"},
	},
	{
		ID:        "allrounder",
		Title:     "Tactical all-rounder",
		RoleClass: "Medium / Heavy Tank",
		Summary:   "Maintains balanced damage, accuracy, and survivability across shifting match templates and vehicle classes.",
		Strengths: []string{
			"Versatile adaptation to city or open maps",
			"Balanced offense and defense metrics",
			"Steady performance regardless of matchmaking spread",
		},
		FocusAreas: []string{
			"Lean into a clear role earlier when team composition demands it",
			"Push damage output on winning flanks without losing safety",
		},
		Tier11Fits: []string{"Object 432U", "XM69 Hacker", "KR-1", "Vz. 63P"},
	},
}

// ComputeCompositeScore computes the 1-99 score and S-F grade from telemetry.
func ComputeCompositeScore(m CommanderTelemetry) CompositeScore {
	scoreAxis := func(val, avg, ceiling float64) float64 {
		if val <= avg {
			return math.Max(15, math.Min(55, 15+((val/math.Max(1, avg))*40)))
		}
		return math.Max(55, math.Min(100, 55+(((val-avg)/math.Max(1, ceiling-avg))*45)))
	}

	wtrScore := scoreAxis(float64(m.GlobalRating), 4800, 11500)
	wrScore := scoreAxis(m.WinRate, 49.0, 64.0)
	dmgScore := scoreAxis(float64(m.AvgDamage), 1100, 3100)
	xpScore := scoreAxis(float64(m.AvgXP), 500, 1050)
	survScore := scoreAxis(m.SurvivalRate, 26.0, 48.0)
	hitScore := scoreAxis(m.HitRatio, 62.0, 82.0)

	weighted := wtrScore*0.25 + wrScore*0.25 + dmgScore*0.22 + xpScore*0.12 + survScore*0.08 + hitScore*0.08
	score := int(math.Round(math.Max(1, math.Min(99, weighted))))

	grade := "F"
	switch {
	case score >= 86:
		grade = "S"
	case score >= 74:
		grade = "A"
	case score >= 62:
		grade = "B"
	case score >= 50:
		grade = "C"
	case score >= 35:
		grade = "D"
	}
	return CompositeScore{Score: score, Grade: grade}
}

// Build30DaySnapshot mirrors the prototype's 30-day projection from career stats.
func Build30DaySnapshot(raw CommanderTelemetry) CommanderTelemetry {
	recentBattles := int(math.Round(float64(raw.Battles) * 0.06))
	if recentBattles < 25 {
		recentBattles = 25
	}
	if recentBattles > raw.Battles && raw.Battles > 0 {
		recentBattles = raw.Battles
	}
	wrShift := (raw.WinRate - 49.5) * 0.25
	recentWr := math.Max(35, math.Min(75, math.Round((raw.WinRate+wrShift)*100)/100))
	recentDmg := int(math.Max(250, math.Round(float64(raw.AvgDamage)*1.06)))
	recentRating := int(math.Max(1000, math.Round(float64(raw.GlobalRating)*1.04)))
	recentXp := int(math.Max(200, math.Round(float64(raw.AvgXP)*1.05)))
	recentSurv := math.Max(10, math.Min(70, math.Round((raw.SurvivalRate*1.03)*100)/100))
	recentHit := math.Max(35, math.Min(92, math.Round((raw.HitRatio*1.02)*100)/100))

	var recentTier [11]int
	for i, b := range raw.TierBattles {
		recentTier[i] = int(math.Round(float64(b) * 0.06))
	}

	out := raw
	out.Battles = recentBattles
	out.WinRate = recentWr
	out.AvgDamage = recentDmg
	out.GlobalRating = recentRating
	out.AvgXP = recentXp
	out.SurvivalRate = recentSurv
	out.HitRatio = recentHit
	out.TierBattles = recentTier
	return out
}

// DiagnosePlaystyle scores combat telemetry and class shares into an archetype profile.
func DiagnosePlaystyle(m CommanderTelemetry) PlaystyleProfile {
	clamp01 := func(v float64) float64 {
		return math.Max(0, math.Min(1, v))
	}

	cb := m.ClassBattles
	totalClassBattles := 0
	for _, n := range cb {
		totalClassBattles += n
	}
	share := func(key string) float64 {
		if totalClassBattles <= 0 {
			return 0
		}
		return float64(cb[key]) / float64(totalClassBattles)
	}

	heavyShare := share("heavyTank")
	mediumShare := share("mediumTank")
	lightShare := share("lightTank")
	tdShare := share("AT_SPG")

	breakdown := []ClassBreakdownItem{
		{Key: "heavyTank", Label: "Heavy tanks", Battles: cb["heavyTank"], Pct: int(math.Round(heavyShare * 100))},
		{Key: "mediumTank", Label: "Medium tanks", Battles: cb["mediumTank"], Pct: int(math.Round(mediumShare * 100))},
		{Key: "lightTank", Label: "Light tanks", Battles: cb["lightTank"], Pct: int(math.Round(lightShare * 100))},
		{Key: "AT_SPG", Label: "Tank destroyers", Battles: cb["AT_SPG"], Pct: int(math.Round(tdShare * 100))},
	}
	sort.SliceStable(breakdown, func(i, j int) bool {
		return breakdown[i].Battles > breakdown[j].Battles
	})

	brawling := clamp01(
		((float64(m.AvgDamage)/2800)*0.35+(float64(m.BlockedPerBattle)/1100)*0.25+(m.SurvivalRate/42)*0.15)*0.75 +
			heavyShare*0.25,
	)
	flanking := clamp01(
		((float64(m.AvgDamage)/2600)*0.35+(m.FragsPerBattle/1.4)*0.25+(float64(m.GlobalRating)/10000)*0.15)*0.75 +
			mediumShare*0.25,
	)
	sniping := clamp01(
		((m.HitRatio/78)*0.4+(float64(m.AvgDamage)/2700)*0.25+(m.SurvivalRate/45)*0.1)*0.75 +
			tdShare*0.25,
	)
	scouting := clamp01(
		((m.SpottedPerBattle/2.2)*0.4+(m.SurvivalRate/44)*0.2+(float64(m.AvgXP)/900)*0.15)*0.75 +
			lightShare*0.25,
	)

	type archScore struct {
		id    string
		score float64
	}
	scores := []archScore{
		{id: "brawler", score: brawling},
		{id: "flanker", score: flanking},
		{id: "marksman", score: sniping},
		{id: "scout", score: scouting},
	}
	sort.SliceStable(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	findArch := func(id string) PlaystyleArchetype {
		for _, a := range playstyleArchetypes {
			if a.ID == id {
				return a
			}
		}
		return playstyleArchetypes[0]
	}

	top := scores[0]
	second := scores[1]
	spread := top.score - second.score

	primary := findArch(top.id)
	if spread < 0.06 {
		primary = findArch("allrounder")
	}
	secondary := findArch(second.id)

	traits := []TacticalTrait{
		{Label: "Damage output", Value: int(math.Round(clamp01(float64(m.AvgDamage)/2800) * 100))},
		{Label: "Gun accuracy", Value: int(math.Round(clamp01(m.HitRatio/80) * 100))},
		{Label: "Vision and spotting", Value: int(math.Round(clamp01(m.SpottedPerBattle/2.2) * 100))},
		{Label: "Survivability", Value: int(math.Round(clamp01(m.SurvivalRate/45) * 100))},
		{Label: "Armor blocking", Value: int(math.Round(clamp01(float64(m.BlockedPerBattle)/1100) * 100))},
		{Label: "Kill pressure", Value: int(math.Round(clamp01(m.FragsPerBattle/1.4) * 100))},
	}

	return PlaystyleProfile{
		Primary:        primary,
		Secondary:      secondary,
		Traits:         traits,
		ClassBreakdown: breakdown,
	}
}
