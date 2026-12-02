package hud

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const fleetStaleAfter = 15 * time.Minute

func mathFloat64Bits(f float64) uint64     { return math.Float64bits(f) }
func mathFloat64FromBits(b uint64) float64 { return math.Float64frombits(b) }

// ActiveFamily classifies the current model into "3p" (Claude/GPT) or "gemini".
func ActiveFamily(model *ModelInfo) string {
	if model == nil {
		return "gemini"
	}
	combined := strings.ToLower(model.ID + " " + model.DisplayName)
	for _, tok := range []string{"claude", "opus", "sonnet", "haiku", "gpt", "o1", "o3", "o4", "3p"} {
		if strings.Contains(combined, tok) {
			return "3p"
		}
	}
	return "gemini"
}

func secondaryFamily(family string) (string, string) {
	if family == "3p" {
		return "gemini", "Gem"
	}
	return "3p", "3P"
}

// ResolveAgySwapDir locates the agy-swap configuration directory.
func ResolveAgySwapDir(getenv func(string) string) string {
	if getenv != nil {
		if override := strings.TrimSpace(getenv("AGY_SWAP_DIR")); override != "" {
			return override
		}
	}
	home := ""
	if getenv != nil {
		home = strings.TrimSpace(getenv("HOME"))
	}
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".gemini", "agy-swap")
}

func parseTierLabel(raw any) string {
	switch v := raw.(type) {
	case string:
		return normalizeTierText(v)
	case map[string]any:
		id, _ := v["id"].(string)
		name, _ := v["name"].(string)
		if t := normalizeTierText(id + " " + name); t != "" {
			return t
		}
	}
	return ""
}

func normalizeTierText(s string) string {
	low := strings.ToLower(strings.TrimSpace(s))
	if low == "" {
		return ""
	}
	if strings.Contains(low, "ultra") {
		return "ULTRA"
	}
	if strings.Contains(low, "pro") {
		return "PRO"
	}
	return ""
}

// LoadAgySwapInfo reads non-secret agy-swap metadata (config.json and accounts.json).
// It never reads vault.json or OS keychains.
func LoadAgySwapInfo(
	data *StatusLineData,
	family string,
	fleetCache map[string]fleetCacheEntry,
	now time.Time,
	getenv func(string) string,
) AgySwapInfo {
	return loadAgySwapInfoWithStateDir(ResolveStateDir(getenv), data, family, fleetCache, now, getenv)
}

func loadAgySwapInfoWithStateDir(
	stateDir string,
	data *StatusLineData,
	family string,
	fleetCache map[string]fleetCacheEntry,
	now time.Time,
	getenv func(string) string,
) AgySwapInfo {
	var email, planTier string
	var hasQuota bool
	if data != nil {
		email = strings.TrimSpace(data.Email)
		planTier = data.PlanTier
		hasQuota = len(data.Quota) > 0
	}

	out := AgySwapInfo{
		ActiveTier: normalizeTierText(planTier),
	}
	dir := ResolveAgySwapDir(getenv)
	if dir == "" {
		if email != "" {
			out.Alias = emailLocalFallback(email)
		}
		return out
	}

	idx, ok := loadCompiledSwapIndex(stateDir, dir)
	if !ok {
		if email != "" {
			out.Alias = emailLocalFallback(email)
		}
		return out
	}

	out.TotalAccounts = len(idx.Accounts)
	emailLower := strings.ToLower(email)
	if email != "" {
		if a, found := idx.AliasByEmail[emailLower]; found {
			out.Alias = a
		}
	}

	if len(idx.Accounts) == 0 {
		if email != "" && out.Alias == "" {
			out.Alias = emailLocalFallback(email)
		}
		return out
	}

	nowNano := now.UnixNano()
	out.Fleet = make([]FleetAccountView, 0, len(idx.Accounts))

	for i := range idx.Accounts {
		acc := &idx.Accounts[i]
		if emailLower != "" && acc.EmailLower == emailLower {
			if out.Alias == "" {
				out.Alias = acc.Alias
			}
			if out.ActiveTier == "" && acc.Tier != "" {
				out.ActiveTier = acc.Tier
			}
			if !hasQuota && len(acc.Buckets) > 0 {
				out.FallbackQuota = evalCompiledBucketsMap(acc, nowNano)
			}
			continue
		}

		fv := buildCompiledFleetAccountView(acc, fleetCache, family, idx.MinRemainingPct, now, nowNano)
		if fv.Status == "ready" {
			out.ReadyReserves++
		}
		if fv.Stale {
			out.StaleFleetCount++
		}
		if fv.AgeSeconds > out.OldestFleetAgeSec {
			out.OldestFleetAgeSec = fv.AgeSeconds
		}
		out.Fleet = append(out.Fleet, fv)
	}

	if email != "" && out.Alias == "" {
		out.Alias = emailLocalFallback(email)
	}

	sortFleetAccounts(out.Fleet)
	return out
}

func buildCompiledFleetAccountView(
	acc *compiledSwapAccount,
	fleetCache map[string]fleetCacheEntry,
	family string,
	minPct int,
	now time.Time,
	nowNano int64,
) FleetAccountView {
	tier := acc.Tier
	hasEffectiveObs := acc.HasObserved
	effectiveObsNano := acc.ObservedUnixNano

	var cachedBuckets map[string]QuotaBucket
	useCached := false
	if len(fleetCache) > 0 {
		if cached, ok := fleetCache[acc.EmailLower]; ok && len(cached.Quota) > 0 {
			cacheObs, hasCacheObs := parseTimestamp(cached.ObservedAt)
			if !acc.HasObserved || (hasCacheObs && cacheObs.UnixNano() > acc.ObservedUnixNano) {
				cachedBuckets = normalizeCachedBuckets(cached.Quota, cacheObs, hasCacheObs, now)
				useCached = true
				hasEffectiveObs = hasCacheObs
				if hasCacheObs {
					effectiveObsNano = cacheObs.UnixNano()
				}
				if tier == "" && cached.Tier != "" {
					tier = cached.Tier
				}
			}
		}
	}

	view := FleetAccountView{
		Email: acc.Email,
		Alias: acc.Alias,
		Tier:  tier,
	}
	if hasEffectiveObs && nowNano > effectiveObsNano {
		age := time.Duration(nowNano - effectiveObsNano)
		view.AgeSeconds = int64(age.Seconds())
		view.Stale = age >= fleetStaleAfter
	}

	if !acc.HasSecret {
		view.Status = "unavailable"
		return view
	}

	secFam, _ := secondaryFamily(family)
	priCooldown := maxCompiledCooldown(acc.Cooldowns, family, nowNano)
	secCooldown := maxCompiledCooldown(acc.Cooldowns, secFam, nowNano)

	var priMin, secMin float64
	var hasPri, hasSec bool
	var priExhaustWait int64

	if useCached {
		pri5h, hasPri5h := lookupBucket(cachedBuckets, family, "5h")
		pri7d, hasPri7d := lookupBucket(cachedBuckets, family, "weekly")
		priMin, hasPri = poolMinRemainingPct(pri5h, hasPri5h, pri7d, hasPri7d)
		priExhaustWait = minPoolResetWait(pri5h, hasPri5h, pri7d, hasPri7d, minPct, now)

		sec5h, hasSec5h := lookupBucket(cachedBuckets, secFam, "5h")
		sec7d, hasSec7d := lookupBucket(cachedBuckets, secFam, "weekly")
		secMin, hasSec = poolMinRemainingPct(sec5h, hasSec5h, sec7d, hasSec7d)
	} else {
		priMin, hasPri, priExhaustWait = evalCompiledPool(acc, family, minPct, nowNano)
		secMin, hasSec, _ = evalCompiledPool(acc, secFam, minPct, nowNano)
	}

	view.PrimaryPct = priMin
	view.SecondaryPct = secMin
	view.HasSecondary = hasSec
	view.LowQuotaBlocked = hasPri && priMin < float64(minPct)

	if priCooldown == 0 && hasPri && priMin >= float64(minPct) {
		view.Status = "ready"
		return view
	}

	wait := priCooldown
	if priExhaustWait > wait {
		wait = priExhaustWait
	}
	view.WaitSeconds = wait

	if !hasPri && priCooldown == 0 {
		view.Status = "unavailable"
		return view
	}

	if secCooldown == 0 && hasSec && secMin >= float64(minPct) {
		view.Status = "partial"
		return view
	}

	view.Status = "cooldown"
	return view
}

func evalCompiledPool(acc *compiledSwapAccount, family string, minPct int, nowNano int64) (minPctOut float64, hasAny bool, maxWait int64) {
	b5, has5 := lookupCompiledBucket(acc.Buckets, family, "5h")
	b7, has7 := lookupCompiledBucket(acc.Buckets, family, "weekly")
	if !has5 && !has7 {
		return 0, false, 0
	}
	var p5, p7 float64
	if has5 {
		var rst int64
		var hasRst bool
		p5, rst, hasRst = evalCompiledBucket(b5, acc.HasObserved, acc.ObservedUnixNano, nowNano)
		if p5 < float64(minPct) && hasRst && rst > maxWait {
			maxWait = rst
		}
	}
	if has7 {
		var rst int64
		var hasRst bool
		p7, rst, hasRst = evalCompiledBucket(b7, acc.HasObserved, acc.ObservedUnixNano, nowNano)
		if p7 < float64(minPct) && hasRst && rst > maxWait {
			maxWait = rst
		}
	}
	switch {
	case has5 && !has7:
		return p5, true, maxWait
	case !has5 && has7:
		return p7, true, maxWait
	case p5 <= p7:
		return p5, true, maxWait
	default:
		return p7, true, maxWait
	}
}

func lookupCompiledBucket(buckets []compiledBucket, family, window string) (compiledBucket, bool) {
	if len(buckets) == 0 {
		return compiledBucket{}, false
	}
	keys := bucketCandidateKeys(family, window)
	for _, key := range keys {
		for _, b := range buckets {
			if b.ID == key {
				return b, true
			}
		}
	}
	for _, b := range buckets {
		lk := strings.ToLower(b.ID)
		if (strings.Contains(lk, family) || (family == "3p" && strings.Contains(lk, "claude"))) &&
			(strings.Contains(lk, window) || (window == "weekly" && strings.Contains(lk, "7d"))) {
			return b, true
		}
	}
	return compiledBucket{}, false
}

func maxCompiledCooldown(cooldowns []compiledCooldown, family string, nowNano int64) int64 {
	var maxSec int64
	for _, cd := range cooldowns {
		if cd.ResetUnixNano <= nowNano {
			continue
		}
		if limitMatchesFamily(cd.Family, family) {
			sec := (cd.ResetUnixNano - nowNano) / int64(time.Second)
			if sec > maxSec {
				maxSec = sec
			}
		}
	}
	return maxSec
}

func normalizeCachedBuckets(raw map[string]QuotaBucket, observedAt time.Time, hasObserved bool, now time.Time) map[string]QuotaBucket {
	out := make(map[string]QuotaBucket, len(raw))
	for k, b := range raw {
		if b.Disabled || b.RemainingFraction == nil {
			out[k] = b
			continue
		}
		if b.ResetTime != nil {
			if ts, ok := parseTimestamp(*b.ResetTime); ok {
				if !ts.After(now) {
					if !hasObserved || ts.After(observedAt) {
						one := 1.0
						b.RemainingFraction = &one
					}
					zero := int64(0)
					b.ResetInSeconds = &zero
				} else {
					sec := int64(ts.Sub(now).Seconds())
					b.ResetInSeconds = &sec
				}
			}
		}
		out[k] = b
	}
	return out
}

func minPoolResetWait(b5h QuotaBucket, has5h bool, b7d QuotaBucket, has7d bool, minPct int, now time.Time) int64 {
	var maxWait int64
	if has5h && bucketRemainingPct(b5h) < float64(minPct) {
		if sec, ok := bucketResetSeconds(b5h, now); ok && sec > maxWait {
			maxWait = sec
		}
	}
	if has7d && bucketRemainingPct(b7d) < float64(minPct) {
		if sec, ok := bucketResetSeconds(b7d, now); ok && sec > maxWait {
			maxWait = sec
		}
	}
	return maxWait
}

func sortFleetAccounts(fleet []FleetAccountView) {
	statusRank := func(s string) int {
		switch s {
		case "ready":
			return 0
		case "partial":
			return 1
		case "cooldown":
			return 2
		default:
			return 3
		}
	}
	tierRank := func(t string) int {
		switch t {
		case "ULTRA":
			return 0
		case "PRO":
			return 1
		default:
			return 2
		}
	}

	sort.Slice(fleet, func(i, j int) bool {
		a, b := fleet[i], fleet[j]
		ra, rb := statusRank(a.Status), statusRank(b.Status)
		if ra != rb {
			return ra < rb
		}
		if a.Status == "ready" {
			pa, pb := int(math.Round(a.PrimaryPct)), int(math.Round(b.PrimaryPct))
			if pa != pb {
				return pa > pb
			}
			ta, tb := tierRank(a.Tier), tierRank(b.Tier)
			if ta != tb {
				return ta < tb
			}
		} else if a.Status == "partial" || a.Status == "cooldown" {
			if a.WaitSeconds != b.WaitSeconds {
				if a.WaitSeconds == 0 {
					return false
				}
				if b.WaitSeconds == 0 {
					return true
				}
				return a.WaitSeconds < b.WaitSeconds
			}
		}
		return strings.ToLower(a.Alias) < strings.ToLower(b.Alias)
	})
}

func emailLocalFallback(email string) string {
	local := strings.TrimSpace(email)
	if at := strings.IndexByte(local, '@'); at > 0 {
		local = local[:at]
	}
	return clip(local, 10)
}

func limitMatchesFamily(limitFamily, activeFam string) bool {
	f := strings.ToLower(strings.TrimSpace(limitFamily))
	if f == "" {
		return true
	}
	if activeFam == "3p" {
		return strings.Contains(f, "3p") || strings.Contains(f, "claude") || strings.Contains(f, "third_party") || strings.Contains(f, "gpt")
	}
	return strings.Contains(f, "gemini")
}
