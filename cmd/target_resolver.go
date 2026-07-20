package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/takutechno/kuroko-webdriver/pkg/browser"

	"github.com/chromedp/chromedp"
)

type labelCandidate struct {
	XPath      string `json:"xpath"`
	Source     string `json:"source"`
	Visible    bool   `json:"visible"`
	Enabled    bool   `json:"enabled"`
	InViewport bool   `json:"inViewport"`
	Label      string `json:"label"`
}

type labelResolveResult struct {
	Candidates []labelCandidate `json:"candidates"`
}

var (
	currentTargetIDFunc     = browser.CurrentTargetID
	loadSnapshotStateFunc   = browser.LoadSnapshotState
	clearSnapshotStateFunc  = browser.ClearSnapshotState
	currentPageIdentityFunc = extractCurrentPageIdentity
)

func resolveActionTargetXPath(ctx context.Context, xpath, label, ref string, labelContains, firstMatch bool) (string, error) {
	targetCount := 0
	if strings.TrimSpace(xpath) != "" {
		targetCount++
	}
	if strings.TrimSpace(label) != "" {
		targetCount++
	}
	if strings.TrimSpace(ref) != "" {
		targetCount++
	}
	if targetCount == 0 {
		return "", fmt.Errorf("--xpath / --label / --ref のいずれか1つを指定してください")
	}
	if targetCount > 1 {
		return "", fmt.Errorf("--xpath / --label / --ref は同時に指定できません")
	}
	if strings.TrimSpace(xpath) != "" {
		return xpath, nil
	}
	if strings.TrimSpace(ref) != "" {
		return resolveXPathByRef(ctx, ref)
	}
	return resolveXPathByLabel(ctx, label, labelContains, firstMatch)
}

func resolveXPathByRef(ctx context.Context, ref string) (string, error) {
	targetID, err := currentTargetIDFunc()
	if err != nil {
		return "", fmt.Errorf("ref 解決用のタブ状態取得に失敗しました: %w", err)
	}
	if strings.TrimSpace(targetID) == "" {
		return "", fmt.Errorf("ref %q は解決できません。先に `kwd read --refs` を実行してください", ref)
	}

	state, err := loadSnapshotStateFunc(targetID)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("ref %q は見つかりません。先に `kwd read --refs` を実行してください", ref)
		}
		return "", fmt.Errorf("snapshot state の読み込みに失敗しました: %w", err)
	}

	identity, err := currentPageIdentityFunc(ctx)
	if err != nil {
		return "", fmt.Errorf("現在ページの識別情報取得に失敗しました: %w", err)
	}
	if !snapshotMatchesIdentity(state, identity) {
		_ = clearSnapshotStateFunc(targetID)
		return "", fmt.Errorf("ref %q は古くなっています。ページ状態が変わったため、`kwd read --refs` をやり直してください", ref)
	}

	xpath, ok := state.Refs[strings.TrimSpace(ref)]
	if !ok || strings.TrimSpace(xpath) == "" {
		return "", fmt.Errorf("ref %q は見つかりません。最新の `kwd read --refs` 出力を使ってください", ref)
	}
	return xpath, nil
}

func resolveXPathByLabel(ctx context.Context, label string, labelContains, firstMatch bool) (string, error) {
	target := strings.TrimSpace(label)
	if target == "" {
		return "", fmt.Errorf("label が空です")
	}

	var result labelResolveResult
	js := fmt.Sprintf(`(function() {
		const target = %q;
		const contains = %t;
		function norm(s) { return (s || "").replace(/\s+/g, " ").trim(); }
		function match(s) {
			const n = norm(s);
			const t = norm(target);
			if (!n || !t) return false;
			return contains ? n.includes(t) : n === t;
		}
		function xpathOf(el) {
			if (!el || el.nodeType !== Node.ELEMENT_NODE) return "";
			if (el.id) return "//" + el.tagName.toLowerCase() + "[@id='" + el.id + "']";
			if (el === document.body) return "/html/body";
			const parts = [];
			let n = el;
			while (n && n.nodeType === Node.ELEMENT_NODE && n !== document.body) {
				let i = 1;
				let p = n.previousElementSibling;
				while (p) { if (p.tagName === n.tagName) i++; p = p.previousElementSibling; }
				parts.unshift(n.tagName.toLowerCase() + "[" + i + "]");
				n = n.parentElement;
			}
			return "/html/body/" + parts.join("/");
		}
		function isVisible(el) {
			if (!el) return false;
			const st = getComputedStyle(el);
			if (st.display === "none" || st.visibility === "hidden") return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		}
		function inViewport(el) {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.bottom > 0 && r.right > 0 && r.top < window.innerHeight && r.left < window.innerWidth;
		}
		function enabled(el) {
			return !!el && !el.disabled;
		}
		function add(cands, seen, el, source, labelText) {
			if (!el) return;
			const xp = xpathOf(el);
			if (!xp || seen.has(xp)) return;
			seen.add(xp);
			cands.push({
				xpath: xp,
				source: source,
				visible: isVisible(el),
				enabled: enabled(el),
				inViewport: inViewport(el),
				label: norm(labelText)
			});
		}

		const controlsQuery = "input,select,textarea,button";
		const cands = [];
		const seen = new Set();

		// 1) label[for]
		for (const lb of document.querySelectorAll("label[for]")) {
			const txt = lb.innerText || lb.textContent || "";
			if (!match(txt)) continue;
			const id = lb.getAttribute("for");
			if (!id) continue;
			add(cands, seen, document.getElementById(id), "label-for", txt);
		}

		// 2) label内包
		for (const lb of document.querySelectorAll("label")) {
			const txt = lb.innerText || lb.textContent || "";
			if (!match(txt)) continue;
			const ctl = lb.querySelector(controlsQuery);
			add(cands, seen, ctl, "label-nested", txt);
		}

		// 3) aria-labelledby
		for (const el of document.querySelectorAll(controlsQuery + ",[aria-labelledby]")) {
			const ids = (el.getAttribute("aria-labelledby") || "").trim();
			if (!ids) continue;
			const labelText = ids.split(/\s+/).map(id => {
				const ref = document.getElementById(id);
				return ref ? (ref.innerText || ref.textContent || "") : "";
			}).join(" ");
			if (!match(labelText)) continue;
			add(cands, seen, el, "aria-labelledby", labelText);
		}

		// 4) aria-label
		for (const el of document.querySelectorAll(controlsQuery + ",[aria-label]")) {
			const txt = el.getAttribute("aria-label") || "";
			if (!match(txt)) continue;
			add(cands, seen, el, "aria-label", txt);
		}

		// 5) button text and value-backed button labels
		for (const el of document.querySelectorAll("button,input[type='button'],input[type='submit'],input[type='reset']")) {
			const txt = el.tagName === "BUTTON"
				? (el.innerText || el.textContent || "")
				: (el.value || "");
			if (!match(txt)) continue;
			add(cands, seen, el, "control-text", txt);
		}

		const srcPri = {"label-for": 0, "label-nested": 1, "aria-labelledby": 2, "aria-label": 3, "control-text": 4};
		cands.sort((a, b) => {
			if (a.visible !== b.visible) return a.visible ? -1 : 1;
			if (a.enabled !== b.enabled) return a.enabled ? -1 : 1;
			if (a.inViewport !== b.inViewport) return a.inViewport ? -1 : 1;
			const pa = srcPri[a.source] ?? 99;
			const pb = srcPri[b.source] ?? 99;
			if (pa !== pb) return pa - pb;
			return a.xpath.localeCompare(b.xpath);
		});

		return { candidates: cands };
	})()`, target, labelContains)

	if err := chromedp.Run(ctx, chromedp.Evaluate(js, &result)); err != nil {
		return "", fmt.Errorf("label 解決に失敗しました: %w", err)
	}
	if len(result.Candidates) == 0 {
		return "", fmt.Errorf("label %q に一致する要素が見つかりません", target)
	}
	if len(result.Candidates) > 1 && !firstMatch {
		max := 3
		if len(result.Candidates) < max {
			max = len(result.Candidates)
		}
		lines := make([]string, 0, max)
		for i := 0; i < max; i++ {
			c := result.Candidates[i]
			lines = append(lines, fmt.Sprintf("%d) %s (%s, visible=%t, enabled=%t)", i+1, c.XPath, c.Source, c.Visible, c.Enabled))
		}
		return "", fmt.Errorf("label %q は複数候補に一致しました。--first-match を指定するか --xpath を使用してください: %s", target, strings.Join(lines, " | "))
	}
	return result.Candidates[0].XPath, nil
}
