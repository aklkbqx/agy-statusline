package hud

import (
	"strconv"
	"strings"
)

// ── Row 2: Multi-Account agy-swap Fleet Deck Builder ───────────────────────

func renderRow2(
	quota map[string]QuotaBucket,
	swapInfo AgySwapInfo,
	family string,
	cols int,
	cfg UserConfig,
	th theme,
) string {
	if len(swapInfo.Fleet) == 0 {
		return ""
	}

	primary5h, has5h := lookupBucket(quota, family, "5h")
	primary7d, has7d := lookupBucket(quota, family, "weekly")
	primaryMinPct, hasPrimaryMin := poolMinRemainingPct(primary5h, has5h, primary7d, has7d)
	lowQuota := hasPrimaryMin && primaryMinPct < cfg.EffectiveLowQuotaPct()

	var bestReady *FleetAccountView
	for i := range swapInfo.Fleet {
		if swapInfo.Fleet[i].Status == "ready" {
			bestReady = &swapInfo.Fleet[i]
			break
		}
	}

	var rightW int
	var rightStr string
	if !cfg.HideFleetSummary {
		rightW, rightStr = renderFleetRightSummary(swapInfo.ReadyReserves, len(swapInfo.Fleet), bestReady, lowQuota, cols, th)
	}
	availLeft := cols
	if rightW > 0 {
		availLeft = cols - rightW - 2
	}

	chips := make([]group, 0, len(swapInfo.Fleet))
	for chipStyle := 3; chipStyle >= 0; chipStyle-- {
		chips = chips[:0]
		totalW := 0
		for i, fv := range swapInfo.Fleet {
			isTopSwap := lowQuota && bestReady != nil && strings.EqualFold(fv.Email, bestReady.Email)
			g := buildFleetChip(fv, family, chipStyle, isTopSwap, th)
			gw := spansWidth(g)
			if i > 0 {
				totalW++
			}
			totalW += gw
			chips = append(chips, g)
		}
		if totalW <= availLeft {
			return joinRow2WithRight(chips, cols, rightW, rightStr, th)
		}
	}

	fitted := fitRow2FallbackChips(swapInfo.Fleet, family, bestReady, lowQuota, availLeft, th)
	if len(fitted) == 0 {
		return rightStr
	}
	return joinRow2WithRight(fitted, cols, rightW, rightStr, th)
}

func joinRow2WithRight(chips []group, cols, rightW int, rightStr string, th theme) string {
	var b strings.Builder
	b.Grow(cols * 6)
	leftW := joinChipsInto(&b, chips, th)
	if rightW > 0 {
		gap := cols - leftW - rightW
		if gap < 2 {
			gap = 2
		}
		b.WriteString(spaces(gap))
		b.WriteString(rightStr)
	}
	return b.String()
}

func fitRow2FallbackChips(
	fleet []FleetAccountView,
	family string,
	bestReady *FleetAccountView,
	lowQuota bool,
	availLeft int,
	th theme,
) []group {
	fitted := make([]group, 0, len(fleet))
	usedW := 0
	for idx, fv := range fleet {
		isTopSwap := lowQuota && bestReady != nil && strings.EqualFold(fv.Email, bestReady.Email)
		g := buildFleetChip(fv, family, 0, isTopSwap, th)
		gw := spansWidth(g)
		sep := 0
		if len(fitted) > 0 {
			sep = 1
		}
		reserveMore := 0
		if len(fleet)-idx-1 > 0 {
			reserveMore = 8
		}
		if usedW+sep+gw+reserveMore <= availLeft {
			fitted = append(fitted, g)
			usedW += sep + gw
			continue
		}
		leftCount := len(fleet) - idx
		if leftCount > 0 && usedW+1+7 <= availLeft {
			fitted = append(fitted, group{{text: "+" + strconv.Itoa(leftCount) + " more", style: th.fg(th.p.Dim)}})
		}
		break
	}
	return fitted
}

func renderFleetRightSummary(readyCount, totalCount int, bestReady *FleetAccountView, lowQuota bool, cols int, th theme) (int, string) {
	if cols < 88 {
		return 0, ""
	}
	countsSuffix := " (" + strconv.Itoa(readyCount) + "/" + strconv.Itoa(totalCount) + ")"
	var g group
	if lowQuota && bestReady != nil {
		if cols >= 112 {
			bg := th.p.BgSwapPill
			name := shortAlias(bestReady.Alias, 12)
			g = group{
				{text: " ", style: th.bgOnly(bg)},
				{text: "⇄", style: th.style(th.p.Green, &bg, true, true)},
				{text: " SWAP READY ", style: th.style(th.p.Green, &bg, true, false)},
				{text: "▸ ", style: th.style(th.p.Dim, &bg, false, false)},
				{text: name, style: th.style(th.p.Text, &bg, true, false)},
				{text: countsSuffix, style: th.style(th.p.Muted, &bg, false, false)},
				{text: " ", style: th.bgOnly(bg)},
			}
		} else {
			name := shortAlias(bestReady.Alias, 10)
			g = group{
				{text: "⇄", style: th.style(th.p.Green, nil, true, true)},
				{text: " next ", style: th.fg(th.p.Green)},
				{text: "▸ ", style: th.fg(th.p.Dim)},
				{text: name, style: th.fg(th.p.Text)},
				{text: countsSuffix, style: th.fg(th.p.Muted)},
			}
		}
	} else {
		fleetCounts := "FLEET " + strconv.Itoa(readyCount) + "/" + strconv.Itoa(totalCount)
		if cols >= 112 {
			g = make(group, 0, 6)
			g = append(g,
				span{text: fleetCounts, style: th.fg(th.p.Muted)},
				span{text: " READY", style: th.fg(th.p.Green)},
			)
			if bestReady != nil {
				g = append(g,
					span{text: " · ", style: th.fg(th.p.Dim)},
					span{text: "next ", style: th.fg(th.p.Dim)},
					span{text: "▸ ", style: th.fg(th.p.Dim)},
					span{text: shortAlias(bestReady.Alias, 12), style: th.fg(th.p.Text)},
				)
			}
		} else {
			g = group{
				{text: fleetCounts + " READY", style: th.fg(th.p.Muted)},
			}
		}
	}
	return renderSpans(g, th)
}

func buildFleetChip(fv FleetAccountView, family string, chipStyle int, isTopSwap bool, th theme) group {
	_, secLabel := secondaryFamily(family)

	var bg *rgb
	if chipStyle >= 2 {
		if isTopSwap {
			b := th.p.BgSwapPill
			bg = &b
		} else {
			b := th.p.BgChipPill
			bg = &b
		}
	}
	styleFn := func(c rgb, bold, blink bool) string {
		return th.style(c, bg, bold, blink)
	}
	padStyle := ""
	if bg != nil {
		padStyle = th.bgOnly(*bg)
	}

	maxAlias := 8
	switch chipStyle {
	case 3:
		maxAlias = 14
	case 2:
		maxAlias = 12
	case 1:
		maxAlias = 11
	}
	name := shortAlias(fv.Alias, maxAlias)

	g := make(group, 0, 11)
	if bg != nil {
		g = append(g, span{text: " ", style: padStyle})
	}

	switch fv.Status {
	case "ready":
		g = appendReadyChipBody(g, fv, name, chipStyle, isTopSwap, bg, padStyle, styleFn, th)
	case "partial":
		g = appendPartialChipBody(g, fv, name, secLabel, chipStyle, padStyle, styleFn, th)
	case "cooldown":
		g = appendCooldownChipBody(g, fv, name, chipStyle, padStyle, styleFn, th)
	default:
		g = append(g, span{text: "◌", style: styleFn(th.p.Dim, false, false)})
		if chipStyle >= 1 {
			g = append(g, span{text: " ", style: padStyle})
		}
		g = append(g,
			span{text: name, style: styleFn(th.p.Dim, false, false)},
			span{text: " ✕", style: styleFn(th.p.Red, false, false)},
		)
	}

	if bg != nil {
		g = append(g, span{text: " ", style: padStyle})
	}
	return g
}

func appendReadyChipBody(
	g group,
	fv FleetAccountView,
	name string,
	chipStyle int,
	isTopSwap bool,
	bg *rgb,
	padStyle string,
	styleFn func(rgb, bool, bool) string,
	th theme,
) group {
	if isTopSwap {
		g = append(g, span{text: "⇄", style: styleFn(th.p.Green, true, true)})
	} else {
		g = append(g, span{text: "●", style: styleFn(th.p.Green, false, false)})
	}
	if chipStyle >= 1 {
		g = append(g, span{text: " ", style: padStyle})
	}
	g = append(g, span{text: name, style: styleFn(th.p.Text, isTopSwap, false)})
	if chipStyle >= 3 && fv.Tier != "" {
		tc := th.p.Cyan
		if fv.Tier == "ULTRA" {
			tc = th.p.Purple
		}
		g = append(g, span{text: " " + fv.Tier, style: styleFn(tc, false, false)})
	}
	pctCol := th.p.Green
	if fv.PrimaryPct <= 25 {
		pctCol = th.p.Amber
	}
	if chipStyle >= 2 {
		g = append(g, span{text: " ", style: padStyle})
		g = append(g, renderLaserBarOnBg(fv.PrimaryPct, 3, pctCol, bg, false, th)...)
	}
	if fv.Stale {
		return append(g,
			span{text: " ~", style: styleFn(th.p.Dim, false, false)},
			span{text: pctString(fv.PrimaryPct), style: styleFn(pctCol, isTopSwap, false)},
		)
	}
	return append(g, span{text: spacePctString(fv.PrimaryPct), style: styleFn(pctCol, isTopSwap, false)})
}

func appendPartialChipBody(
	g group,
	fv FleetAccountView,
	name string,
	secLabel string,
	chipStyle int,
	padStyle string,
	styleFn func(rgb, bool, bool) string,
	th theme,
) group {
	g = append(g, span{text: "◐", style: styleFn(th.p.Amber, false, false)})
	if chipStyle >= 1 {
		g = append(g, span{text: " ", style: padStyle})
	}
	g = append(g, span{text: name, style: styleFn(th.p.Muted, false, false)})
	if chipStyle >= 3 && fv.Tier != "" {
		tc := th.p.Cyan
		if fv.Tier == "ULTRA" {
			tc = th.p.Purple
		}
		g = append(g, span{text: " " + fv.Tier, style: styleFn(tc, false, false)})
	}
	g = appendChipWaitOrPct(g, fv, th.p.Amber, styleFn, th)
	if chipStyle >= 2 && fv.HasSecondary {
		g = append(g,
			span{text: " · ", style: styleFn(th.p.Dim, false, false)},
			span{text: secLabel + spacePctString(fv.SecondaryPct), style: styleFn(th.p.Green, false, false)},
		)
	}
	return g
}

func appendCooldownChipBody(
	g group,
	fv FleetAccountView,
	name string,
	chipStyle int,
	padStyle string,
	styleFn func(rgb, bool, bool) string,
	th theme,
) group {
	g = append(g, span{text: "◌", style: styleFn(th.p.Dim, false, false)})
	if chipStyle >= 1 {
		g = append(g, span{text: " ", style: padStyle})
	}
	g = append(g, span{text: name, style: styleFn(th.p.Muted, false, false)})
	return appendChipWaitOrPct(g, fv, th.p.Red, styleFn, th)
}

func appendChipWaitOrPct(
	g group,
	fv FleetAccountView,
	noWaitPctCol rgb,
	styleFn func(rgb, bool, bool) string,
	th theme,
) group {
	if fv.WaitSeconds <= 0 {
		return append(g, span{text: spacePctString(fv.PrimaryPct), style: styleFn(noWaitPctCol, false, false)})
	}
	if fv.LowQuotaBlocked && fv.PrimaryPct > 0 {
		g = append(g, span{text: spacePctString(fv.PrimaryPct), style: styleFn(th.p.Red, false, false)})
	}
	return append(g, span{text: " ◷" + formatCompactSpan(fv.WaitSeconds), style: styleFn(th.p.Amber, false, false)})
}

func joinChipsInto(b *strings.Builder, chips []group, th theme) int {
	totalW := 0
	for i, g := range chips {
		if i > 0 {
			b.WriteByte(' ')
			totalW++
		}
		totalW += renderSpansInto(b, g, th)
	}
	return totalW
}
