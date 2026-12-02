package hud

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	swapCacheMagic   = "AGYS"
	swapCacheVersion = uint16(1)
	maxSwapCacheStr  = 1 << 20
)

type fileStatSig struct {
	Exists  bool
	ModNano int64
	Size    int64
}

type compiledCooldown struct {
	Family        string
	ResetUnixNano int64
}

type compiledBucket struct {
	ID                string
	RemainingFraction float64
	HasReset          bool
	ResetUnixNano     int64
}

type compiledSwapAccount struct {
	Email            string
	EmailLower       string
	Alias            string
	Tier             string
	HasSecret        bool
	HasObserved      bool
	ObservedUnixNano int64
	Cooldowns        []compiledCooldown
	Buckets          []compiledBucket
}

type compiledSwapIndex struct {
	SwapDir         string
	CfgSig          fileStatSig
	AccSig          fileStatSig
	MinRemainingPct int
	AliasByEmail    map[string]string
	Accounts        []compiledSwapAccount
}

func statSig(path string) fileStatSig {
	st, err := os.Stat(path)
	if err != nil {
		return fileStatSig{}
	}
	return fileStatSig{
		Exists:  true,
		ModNano: st.ModTime().UnixNano(),
		Size:    st.Size(),
	}
}

func loadCompiledSwapIndex(stateDir, swapDir string) (*compiledSwapIndex, bool) {
	cfgPath := filepath.Join(swapDir, "config.json")
	accPath := filepath.Join(swapDir, "accounts.json")
	cfgSig := statSig(cfgPath)
	accSig := statSig(accPath)
	if !cfgSig.Exists && !accSig.Exists {
		return nil, false
	}

	cachePath := ""
	if stateDir != "" {
		cachePath = filepath.Join(stateDir, "swap-cache.bin")
		if idx, ok := readCachedSwapIndex(cachePath, swapDir, cfgSig, accSig); ok {
			return idx, true
		}
	}

	idx := buildCompiledSwapIndex(swapDir, cfgPath, accPath, cfgSig, accSig)
	if cachePath != "" {
		_ = writeBytesAtomic(stateDir, cachePath, encodeCompiledSwapIndex(idx), false)
	}
	return idx, true
}

func readCachedSwapIndex(cachePath, swapDir string, cfgSig, accSig fileStatSig) (*compiledSwapIndex, bool) {
	raw, err := os.ReadFile(cachePath)
	if err != nil {
		return nil, false
	}
	idx, ok := decodeCompiledSwapIndex(raw)
	if !ok || idx.SwapDir != swapDir || idx.CfgSig != cfgSig || idx.AccSig != accSig {
		return nil, false
	}
	return idx, true
}

func buildCompiledSwapIndex(swapDir, cfgPath, accPath string, cfgSig, accSig fileStatSig) *compiledSwapIndex {
	var cfg agySwapConfig
	if cfgSig.Exists {
		if rawCfg, err := os.ReadFile(cfgPath); err == nil {
			_ = json.Unmarshal(rawCfg, &cfg)
		}
	}
	minPct := cfg.Policy.MinRemainingPct
	if minPct <= 0 {
		minPct = 10
	}

	var accounts map[string]agySwapAccount
	if accSig.Exists {
		if rawAcc, err := os.ReadFile(accPath); err == nil {
			_ = json.Unmarshal(rawAcc, &accounts)
		}
	}

	aliasByEmail := buildConfigAliasMap(cfg.Aliases)
	idx := &compiledSwapIndex{
		SwapDir:         swapDir,
		CfgSig:          cfgSig,
		AccSig:          accSig,
		MinRemainingPct: minPct,
		AliasByEmail:    aliasByEmail,
		Accounts:        make([]compiledSwapAccount, 0, len(accounts)),
	}
	if len(accounts) == 0 {
		return idx
	}

	accKeys := make([]string, 0, len(accounts))
	for k := range accounts {
		accKeys = append(accKeys, k)
	}
	sort.Strings(accKeys)
	for _, key := range accKeys {
		idx.Accounts = append(idx.Accounts, compileSwapAccount(key, accounts[key], aliasByEmail))
	}
	return idx
}

func compileSwapAccount(key string, acc agySwapAccount, aliasByEmail map[string]string) compiledSwapAccount {
	accEmail := strings.TrimSpace(acc.Email)
	if accEmail == "" {
		accEmail = key
	}
	emailLower := strings.ToLower(accEmail)

	alias := aliasByEmail[emailLower]
	if alias == "" {
		alias = strings.TrimSpace(acc.Name)
	}
	if alias == "" {
		alias = emailLocalFallback(accEmail)
	}

	ca := compiledSwapAccount{
		Email:      accEmail,
		EmailLower: emailLower,
		Alias:      alias,
		HasSecret:  strings.TrimSpace(acc.SecretRef) != "",
		Cooldowns:  compileAccountCooldowns(acc.QuotaLimits),
	}
	if acc.QuotaSnapshot != nil {
		ca.Tier = parseTierLabel(acc.QuotaSnapshot.Tier)
		if obs, ok := parseTimestamp(acc.QuotaSnapshot.ObservedAt); ok {
			ca.HasObserved = true
			ca.ObservedUnixNano = obs.UnixNano()
		}
		ca.Buckets = compileAccountBuckets(acc.QuotaSnapshot.Groups)
	}
	return ca
}

func compileAccountCooldowns(limits map[string]agySwapQuotaLimit) []compiledCooldown {
	if len(limits) == 0 {
		return nil
	}
	limKeys := make([]string, 0, len(limits))
	for lk := range limits {
		limKeys = append(limKeys, lk)
	}
	sort.Strings(limKeys)

	out := make([]compiledCooldown, 0, len(limKeys))
	for _, lk := range limKeys {
		lim := limits[lk]
		if ts, ok := parseTimestamp(lim.ResetAt); ok {
			out = append(out, compiledCooldown{
				Family:        lim.Family,
				ResetUnixNano: ts.UnixNano(),
			})
		}
	}
	return out
}

func compileAccountBuckets(groups []agySwapQuotaGroup) []compiledBucket {
	if len(groups) == 0 {
		return nil
	}
	out := make([]compiledBucket, 0, 4)
	for _, grp := range groups {
		for _, b := range grp.Buckets {
			id := strings.TrimSpace(b.ID)
			if id == "" {
				continue
			}
			cb := compiledBucket{
				ID:                id,
				RemainingFraction: clamp(b.RemainingFraction, 0, 1),
			}
			if ts, ok := parseTimestamp(b.ResetAt); ok {
				cb.HasReset = true
				cb.ResetUnixNano = ts.UnixNano()
			}
			out = append(out, cb)
		}
	}
	return out
}

func buildConfigAliasMap(aliases map[string]string) map[string]string {
	if len(aliases) == 0 {
		return nil
	}
	keys := make([]string, 0, len(aliases))
	for k := range aliases {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make(map[string]string, len(aliases))
	// Preserve resolveAlias priority: value==email (alias->email) takes precedence over key==email.
	for _, k := range keys {
		alias := strings.TrimSpace(k)
		email := strings.TrimSpace(aliases[k])
		if alias == "" || email == "" {
			continue
		}
		lowEmail := strings.ToLower(email)
		if _, exists := out[lowEmail]; !exists {
			out[lowEmail] = alias
		}
	}
	for _, k := range keys {
		email := strings.TrimSpace(k)
		alias := strings.TrimSpace(aliases[k])
		if email == "" || alias == "" {
			continue
		}
		lowEmail := strings.ToLower(email)
		if _, exists := out[lowEmail]; !exists {
			out[lowEmail] = alias
		}
	}
	return out
}

func evalCompiledBucket(b compiledBucket, hasObs bool, obsNano, nowNano int64) (pct float64, resetSec int64, hasReset bool) {
	frac := clamp(b.RemainingFraction, 0, 1)
	if b.HasReset {
		hasReset = true
		if b.ResetUnixNano <= nowNano {
			if !hasObs || b.ResetUnixNano > obsNano {
				frac = 1.0
			}
			resetSec = 0
		} else {
			resetSec = (b.ResetUnixNano - nowNano) / int64(time.Second)
		}
	}
	return clamp(frac*100.0, 0, 100), resetSec, hasReset
}

func evalCompiledBucketsMap(acc *compiledSwapAccount, nowNano int64) map[string]QuotaBucket {
	if acc == nil || len(acc.Buckets) == 0 {
		return nil
	}
	out := make(map[string]QuotaBucket, len(acc.Buckets))
	for _, b := range acc.Buckets {
		frac := clamp(b.RemainingFraction, 0, 1)
		var resetInPtr *int64
		var resetTimePtr *string
		if b.HasReset {
			iso := time.Unix(0, b.ResetUnixNano).UTC().Format(time.RFC3339)
			resetTimePtr = &iso
			if b.ResetUnixNano <= nowNano {
				if !acc.HasObserved || b.ResetUnixNano > acc.ObservedUnixNano {
					frac = 1.0
				}
				zero := int64(0)
				resetInPtr = &zero
			} else {
				sec := (b.ResetUnixNano - nowNano) / int64(time.Second)
				resetInPtr = &sec
			}
		}
		f := clamp(frac, 0, 1)
		out[b.ID] = QuotaBucket{
			RemainingFraction: &f,
			ResetTime:         resetTimePtr,
			ResetInSeconds:    resetInPtr,
		}
	}
	return out
}
