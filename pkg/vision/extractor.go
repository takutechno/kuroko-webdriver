package vision

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/chromedp/chromedp"
)

type ExtractTextOptions struct {
	MaxChars       int
	MaxNodes       int
	TrimWhitespace bool
	Dedupe         bool
}

type DOMExtractOptions struct {
	XPath           string
	InteractiveOnly bool
	MaxDepth        int
}

type SearchResultsOptions struct {
	MaxResults      int
	IncludeDomains  []string
	ExcludeDomains  []string
	PreferDomains   []string
	ExcludePatterns []string
}

// ExtractDOM returns a chromedp action that evaluates the page and extracts a simplified JSON representation.
// The result is stored in the provided pointer.
func ExtractDOM(res *string) chromedp.Action {
	return ExtractDOMWithOptions(res, DOMExtractOptions{})
}

// ExtractSummary extracts lightweight page structure summary as compact JSON object.
func ExtractSummary(res *string) chromedp.Action {
	return chromedp.Evaluate(summaryJS, res)
}

// ExtractSearchResults extracts structured search results from the current page.
func ExtractSearchResults(res *string, maxResults int) chromedp.Action {
	return ExtractSearchResultsWithOptions(res, SearchResultsOptions{MaxResults: maxResults})
}

// ExtractSearchResultsWithOptions extracts structured search results from the current page.
func ExtractSearchResultsWithOptions(res *string, opts SearchResultsOptions) chromedp.Action {
	if opts.MaxResults <= 0 {
		opts.MaxResults = 10
	}
	js := fmt.Sprintf(
		searchResultsJS,
		opts.MaxResults,
		mustJSONString(opts.IncludeDomains),
		mustJSONString(opts.ExcludeDomains),
		mustJSONString(opts.PreferDomains),
		mustJSONString(opts.ExcludePatterns),
	)
	return chromedp.Evaluate(js, res)
}

func mustJSONString(v any) string {
	if v == nil {
		return "[]"
	}
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	if string(data) == "null" {
		return "[]"
	}
	return string(data)
}

// ExtractDOMWithXPath extracts a simplified JSON representation scoped to a specific XPath.
func ExtractDOMWithXPath(res *string, xpath string) chromedp.Action {
	return ExtractDOMWithOptions(res, DOMExtractOptions{XPath: xpath})
}

// ExtractDOMWithOptions extracts a simplified JSON representation with optional filtering controls.
func ExtractDOMWithOptions(res *string, opts DOMExtractOptions) chromedp.Action {
	js := buildDOMDistillerJS(opts)
	return chromedp.Evaluate(js, res)
}

// ExtractTextByXPath extracts innerText for nodes matched by XPath as compact JSON.
func ExtractTextByXPath(res *string, xpath string, maxChars int) chromedp.Action {
	return ExtractTextByXPathWithOptions(res, xpath, ExtractTextOptions{
		MaxChars: maxChars,
	})
}

// ExtractTextByXPathWithOptions extracts innerText for nodes matched by XPath as compact JSON with output controls.
func ExtractTextByXPathWithOptions(res *string, xpath string, opts ExtractTextOptions) chromedp.Action {
	quoted := strconv.Quote(xpath)
	js := fmt.Sprintf(
		extractTextByXPathJS,
		quoted,
		opts.MaxChars,
		opts.MaxNodes,
		opts.TrimWhitespace,
		opts.Dedupe,
	)
	return chromedp.Evaluate(js, res)
}

// ExtractPageIdentity extracts a compact page identity used to validate saved refs.
func ExtractPageIdentity(res *string) chromedp.Action {
	return chromedp.Evaluate(pageIdentityJS, res)
}

func buildDOMDistillerJS(opts DOMExtractOptions) string {
	return fmt.Sprintf(
		domDistillerJSTemplate,
		strconv.Quote(opts.XPath),
		opts.InteractiveOnly,
		opts.MaxDepth,
	)
}

const domDistillerJSTemplate = `(function() {
    const rootXPath = %s;
    const interactiveOnly = %t;
    const maxDepth = %d;
    let idCounter = 1;
    const result = [];

    function isVisible(el) {
        if (!el) return false;
        const style = window.getComputedStyle(el);
        if (style.display === 'none' || style.visibility === 'hidden') return false;
        if (parseFloat(style.opacity) === 0) return false;
        const rect = el.getBoundingClientRect();
        if (rect.width === 0 || rect.height === 0) return false;
        return true;
    }

    function getXPath(element) {
        if (!element || !element.tagName) return '';
        if (element.id !== '') {
            return "//" + element.tagName.toLowerCase() + "[@id='" + element.id + "']";
        }
        if (!element.parentNode) {
            return '/' + element.tagName.toLowerCase();
        }
        if (element === document.body) return '/html/body';

        let ix = 0;
        const siblings = element.parentNode.childNodes;
        for (let i = 0; i < siblings.length; i++) {
            const sibling = siblings[i];
            if (sibling === element) {
                return getXPath(element.parentNode) + '/' + element.tagName.toLowerCase() + '[' + (ix + 1) + ']';
            }
            if (sibling.nodeType === 1 && sibling.tagName === element.tagName) {
                ix++;
            }
        }
    }

    function attr(el, name) {
        const v = el.getAttribute(name);
        return v ? v : "";
    }

    function clonePath(path) {
        return Array.isArray(path) ? path.slice() : [];
    }

    const root = (() => {
        if (!rootXPath) {
            return document.body || document.documentElement;
        }
        try {
            return document.evaluate(rootXPath, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue;
        } catch (_) {
            return null;
        }
    })();

    if (!root) {
        return JSON.stringify([]);
    }

    // Interactive tags
    const interactiveTags = new Set(['A', 'BUTTON', 'INPUT', 'TEXTAREA', 'SELECT']);

    // Tags to ignore
    const ignoreTags = new Set(['SCRIPT', 'STYLE', 'SVG', 'PATH', 'NOSCRIPT', 'META', 'LINK']);

    function traverse(node, context, depth) {
        if (!node) return;
        if (node.nodeType === Node.TEXT_NODE) {
            return;
        }

        if (node.nodeType !== Node.ELEMENT_NODE) return;
        if (maxDepth > 0 && depth > maxDepth) return;

        const el = node;
        const tagName = el.tagName;
        const isFrame = (tagName === 'IFRAME' || tagName === 'FRAME');
        const isMainDocument = (el.ownerDocument === document);
        const currentContext = context || { framePath: [], shadowHostPath: [] };

        if (ignoreTags.has(tagName)) return;
        const isRootNode = (el === root || el === document.body || el === document.documentElement);
        if (!isRootNode && !isVisible(el) && !isFrame && isMainDocument) return;

        // Check if interesting
        const isInteractive = interactiveTags.has(tagName) || !!el.onclick || el.getAttribute('role') === 'button';

        const rect = el.getBoundingClientRect();

        if (isInteractive || (tagName.match(/^H[1-6]$/)) || tagName === 'P' || tagName === 'SPAN' || tagName === 'DIV' || tagName === 'IFRAME' || tagName === 'FRAME') {
             const ownText = Array.from(el.childNodes)
                .filter(n => n.nodeType === Node.TEXT_NODE)
                .map(n => n.textContent.trim())
                .join(" ")
                .trim();

             let text = "";
             if (tagName === 'INPUT') {
                 text = el.value || el.placeholder || "";
             } else if (tagName === 'IFRAME' || tagName === 'FRAME') {
                 text = attr(el, "src");
             } else if (ownText.length > 0) {
                 text = ownText;
             } else if (isInteractive) {
                 text = (el.innerText || "").substring(0, 50);
             }

             if ((isInteractive || text.length > 0) && (!interactiveOnly || isInteractive)) {
                 result.push({
                     id: idCounter++,
                     depth: depth,
                     tag: tagName.toLowerCase(),
                     text: text,
                     xpath: getXPath(el),
                     frame_path: clonePath(currentContext.framePath),
                     shadow_host_path: clonePath(currentContext.shadowHostPath),
                     directly_actionable: currentContext.framePath.length === 0 && currentContext.shadowHostPath.length === 0,
                     interactive: !!isInteractive,
                     attributes: {
                         href: attr(el, "href"),
                         src: attr(el, "src"),
                         placeholder: attr(el, "placeholder"),
                         "aria-label": attr(el, "aria-label"),
                         alt: attr(el, "alt"),
                         title: attr(el, "title")
                     },
                     rect: {
                         x: rect.x,
                         y: rect.y,
                         width: rect.width,
                         height: rect.height
                     }
                 });
             }
        }

        const children = Array.from(el.children || []);
        for (let i = 0; i < children.length; i++) {
            traverse(children[i], currentContext, depth + 1);
        }

        if (el.shadowRoot) {
            const shadowContext = {
                framePath: clonePath(currentContext.framePath),
                shadowHostPath: clonePath(currentContext.shadowHostPath).concat([getXPath(el)])
            };
            const shadowChildren = Array.from(el.shadowRoot.children || []);
            for (let i = 0; i < shadowChildren.length; i++) {
                traverse(shadowChildren[i], shadowContext, depth + 1);
            }
        }

        if (isFrame) {
            try {
                const childDoc = el.contentDocument;
                if (childDoc) {
                    traverse(childDoc.body || childDoc.documentElement, {
                        framePath: clonePath(currentContext.framePath).concat([getXPath(el)]),
                        shadowHostPath: clonePath(currentContext.shadowHostPath)
                    }, depth + 1);
                }
            } catch (e) {
                // Ignore cross-origin frame access errors.
            }
        }
    }

    traverse(root, { framePath: [], shadowHostPath: [] }, 0);
    return JSON.stringify(result);
})();`

const extractTextByXPathJS = `(function() {
    const targetXPath = %s;
    const maxChars = %d;
    const maxNodes = %d;
    const trimWhitespace = %t;
    const dedupe = %t;
    const result = [];
    const seen = new Set();

    function normalizeText(text) {
        if (trimWhitespace) {
            return text.replace(/\s+/g, ' ').trim();
        }
        return text.trim();
    }

    function clonePath(path) {
        return Array.isArray(path) ? path.slice() : [];
    }

    function xpathOfFrame(el) {
        if (!el || !el.tagName) return '';
        if (el.id) return "//" + el.tagName.toLowerCase() + "[@id='" + el.id + "']";
        if (el === document.body) return "/html/body";
        const parts = [];
        let node = el;
        while (node && node.nodeType === Node.ELEMENT_NODE && node !== document.body) {
            let i = 1;
            let sib = node.previousElementSibling;
            while (sib) {
                if (sib.tagName === node.tagName) i++;
                sib = sib.previousElementSibling;
            }
            parts.unshift(node.tagName.toLowerCase() + "[" + i + "]");
            node = node.parentElement;
        }
        return "/html/body/" + parts.join("/");
    }

    function collectFromDocument(doc, context) {
        if (!doc) return;
        const currentContext = context || { framePath: [] };
        let snapshot;
        try {
            snapshot = doc.evaluate(targetXPath, doc, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null);
        } catch (e) {
            return;
        }

        for (let i = 0; i < snapshot.snapshotLength; i++) {
            if (maxNodes > 0 && result.length >= maxNodes) break;
            const el = snapshot.snapshotItem(i);
            if (!el) continue;
            let text = normalizeText(el.innerText || el.textContent || '');
            if (!text) continue;
            if (maxChars > 0 && text.length > maxChars) {
                text = text.substring(0, maxChars);
            }
            if (dedupe && seen.has(text)) continue;
            if (dedupe) seen.add(text);
            result.push({
                text: text,
                xpath: targetXPath,
                tag: el.tagName ? el.tagName.toLowerCase() : '',
                frame_path: clonePath(currentContext.framePath),
                directly_actionable: currentContext.framePath.length === 0
            });
        }

        if (maxNodes > 0 && result.length >= maxNodes) return;

        const frames = doc.querySelectorAll('iframe,frame');
        for (let i = 0; i < frames.length; i++) {
            try {
                const childDoc = frames[i].contentDocument;
                if (childDoc) {
                    collectFromDocument(childDoc, {
                        framePath: clonePath(currentContext.framePath).concat([xpathOfFrame(frames[i])])
                    });
                }
            } catch (e) {
                // Ignore cross-origin frame access errors.
            }
            if (maxNodes > 0 && result.length >= maxNodes) return;
        }
    }

    collectFromDocument(document, { framePath: [] });
    return JSON.stringify(result);
})();`

const pageIdentityJS = `(function() {
    function q(sel) {
        try {
            return Array.from(document.querySelectorAll(sel));
        } catch (_) {
            return [];
        }
    }

    function normText(value) {
        return String(value || "").replace(/\s+/g, " ").trim();
    }

    return JSON.stringify({
        url: window.location.href || "",
        title: document.title || "",
        body_text_length: normText(document.body && document.body.innerText).length,
        interactive_count: q("a,button,input,select,textarea,[role='button']").length
    });
})();`

const summaryJS = `(function() {
    function q(sel) {
        try {
            return Array.from(document.querySelectorAll(sel));
        } catch (_) {
            return [];
        }
    }

    function xpathOf(el) {
        if (!el || el.nodeType !== Node.ELEMENT_NODE) return "";
        if (el.id) return "//" + el.tagName.toLowerCase() + "[@id='" + el.id + "']";
        if (el === document.body) return "/html/body";
        const parts = [];
        let node = el;
        while (node && node.nodeType === Node.ELEMENT_NODE && node !== document.body) {
            let i = 1;
            let sib = node.previousElementSibling;
            while (sib) {
                if (sib.tagName === node.tagName) i++;
                sib = sib.previousElementSibling;
            }
            parts.unshift(node.tagName.toLowerCase() + "[" + i + "]");
            node = node.parentElement;
        }
        return "/html/body/" + parts.join("/");
    }

    function visible(el) {
        if (!el) return false;
        const style = window.getComputedStyle(el);
        if (style.display === "none" || style.visibility === "hidden") return false;
        if (parseFloat(style.opacity || "1") === 0) return false;
        const rect = el.getBoundingClientRect();
        return rect.width > 0 && rect.height > 0;
    }

    function normText(value) {
        return String(value || "").replace(/\s+/g, " ").trim();
    }

    function clipText(value, maxChars) {
        const text = normText(value);
        if (text.length <= maxChars) return text;
        return text.slice(0, Math.max(0, maxChars - 1)).trim() + "…";
    }

    function metaByName(name) {
        const el = document.querySelector('meta[name="' + name + '"]');
        return normText(el && el.getAttribute("content"));
    }

    function metaByProperty(name) {
        const el = document.querySelector('meta[property="' + name + '"]');
        return normText(el && el.getAttribute("content"));
    }

    function firstText(selectors) {
        for (const sel of selectors) {
            const el = document.querySelector(sel);
            const text = normText(el && (el.content || el.getAttribute && el.getAttribute("content") || el.innerText || el.textContent));
            if (text) return text;
        }
        return "";
    }

    function canonicalURL() {
        const link = document.querySelector('link[rel="canonical"]');
        return normText(link && link.getAttribute("href"));
    }

    function detectBlocked() {
        const title = normText(document.title).toLowerCase();
        const body = clipText(document.body && document.body.innerText, 2000).toLowerCase();
        const joined = (title + "\n" + body).trim();
        const checks = [
            { reason: "captcha", patterns: [/captcha/, /verify you are human/, /are you human/, /security check/, /challenge required/] },
            { reason: "interstitial", patterns: [/checking your browser/, /attention required/, /cloudflare/, /enable javascript and cookies to continue/] },
            { reason: "waiting_page", patterns: [/please wait/, /just a moment/, /please stand by/, /しばらくお待ちください/, /アクセスを確認しています/, /verification in progress/] }
        ];
        for (const check of checks) {
            if (check.patterns.some((pattern) => pattern.test(joined))) {
                return { blocked: true, reason: check.reason };
            }
        }
        return { blocked: false, reason: "" };
    }

    function normalizePublishedAt(raw) {
        const text = normText(raw);
        if (!text) return "";
        let m = text.match(/^(\d{4})[-\/\.](\d{1,2})[-\/\.](\d{1,2})(?:[T\s](\d{1,2}:\d{2}(?::\d{2})?(?:\.\d+)?(?:Z|[+\-]\d{2}:?\d{2})?))?$/);
        if (m) {
            const year = m[1];
            const month = m[2].padStart(2, "0");
            const day = m[3].padStart(2, "0");
            if (m[4]) {
                return year + "-" + month + "-" + day + "T" + m[4].replace(" ", "");
            }
            return year + "-" + month + "-" + day;
        }
        const parsed = new Date(text);
        if (!Number.isNaN(parsed.getTime()) && /\d{4}/.test(text)) {
            return parsed.toISOString();
        }
        return text;
    }

    function flattenJSONLD(input, out) {
        if (!input) return;
        if (Array.isArray(input)) {
            for (const item of input) flattenJSONLD(item, out);
            return;
        }
        if (typeof input !== "object") return;
        out.push(input);
        if (Array.isArray(input["@graph"])) {
            for (const item of input["@graph"]) flattenJSONLD(item, out);
        }
    }

    function structuredArticleMeta() {
        const items = [];
        for (const script of q('script[type="application/ld+json"]')) {
            const text = normText(script.textContent);
            if (!text) continue;
            try {
                flattenJSONLD(JSON.parse(text), items);
            } catch (_) {
            }
        }

        const out = {
            type: "",
            headline: "",
            publishedAtRaw: "",
            publishedAt: "",
            publishedAtConfidence: 0
        };
        for (const item of items) {
            const types = ([]).concat(item["@type"] || []).map((v) => String(v || "").toLowerCase());
            const isNews = types.includes("newsarticle");
            const isArticle = isNews || types.includes("article") || types.includes("blogposting") || types.includes("report");
            if (!isArticle) continue;
            if (!out.type) {
                out.type = isNews ? "newsarticle" : "article";
            }
            if (!out.headline) {
                out.headline = normText(item.headline || item.name);
            }
            if (!out.publishedAtRaw) {
                const raw = normText(item.datePublished || item.dateCreated || item.uploadDate);
                if (raw) {
                    out.publishedAtRaw = raw;
                    out.publishedAt = normalizePublishedAt(raw);
                    out.publishedAtConfidence = 0.96;
                }
            }
        }
        return out;
    }

    function resolveHeadline(structured) {
        return structured.headline || firstText([
            'meta[property="og:title"]',
            'meta[name="twitter:title"]',
            'article h1',
            'main h1',
            'h1'
        ]);
    }

    function resolvePublishedAt(structured) {
        if (structured.publishedAt) {
            return {
                raw: structured.publishedAtRaw,
                normalized: structured.publishedAt,
                confidence: structured.publishedAtConfidence,
                source: "jsonld"
            };
        }

        const metaValue = firstText([
            'meta[property="article:published_time"]',
            'meta[name="article:published_time"]',
            'meta[name="pubdate"]',
            'meta[name="publish-date"]',
            'meta[name="date"]',
            'meta[itemprop="datePublished"]',
            'meta[property="og:article:published_time"]'
        ]);
        if (metaValue) {
            return {
                raw: metaValue,
                normalized: normalizePublishedAt(metaValue),
                confidence: 0.95,
                source: "meta"
            };
        }

        const timeEl = document.querySelector("article time[datetime], main time[datetime], time[datetime], article time, main time");
        if (!timeEl) {
            return { raw: "", normalized: "", confidence: 0, source: "" };
        }
        const raw = normText(timeEl.getAttribute("datetime") || timeEl.innerText || timeEl.textContent);
        return {
            raw: raw,
            normalized: normalizePublishedAt(raw),
            confidence: timeEl.getAttribute("datetime") ? 0.9 : 0.65,
            source: timeEl.getAttribute("datetime") ? "time_datetime" : "time_text"
        };
    }

    function extractSearchResults(maxResults) {
        function resultRoot(el) {
            return el.closest("#search .g, #search .Gx5Zad, #search .MjjYud, #search [data-snc], #search [data-hveid], .b_algo, article, .result") || el.parentElement;
        }

        function badHref(rawHref) {
            if (!rawHref) return true;
            let parsed;
            try {
                parsed = new URL(rawHref, window.location.href);
            } catch (_) {
                return true;
            }
            if (!/^https?:$/i.test(parsed.protocol)) return true;
            const host = parsed.hostname.replace(/^www\./, "").toLowerCase();
            if (host.endsWith("google.com")) return true;
            if (host.endsWith("google.co.jp")) return true;
            return false;
        }

        const results = [];
        const seen = new Set();
        const anchors = q("#search a[href], .b_algo a[href], article a[href], a[href]");
        for (const anchor of anchors) {
            const href = normText(anchor.href || anchor.getAttribute("href"));
            if (badHref(href)) continue;
            const title = normText((anchor.querySelector("h3") && anchor.querySelector("h3").innerText) || anchor.getAttribute("aria-label") || anchor.innerText);
            if (!title || title.length < 4) continue;
            const root = resultRoot(anchor);
            const rootText = normText(root && root.innerText);
            if (/people also ask|related searches|images for|videos/i.test(rootText)) continue;
            if (seen.has(href)) continue;
            seen.add(href);
            results.push({ rank: results.length + 1, title: title, href: href, xpath: xpathOf(anchor) });
            if (results.length >= maxResults) break;
        }
        return results;
    }

    function score(el) {
        let s = 0;
        const tag = (el.tagName || "").toLowerCase();
        const role = (el.getAttribute("role") || "").toLowerCase();
        const idc = ((el.id || "") + " " + (el.className || "")).toLowerCase();
        if (tag === "main" || role === "main") s += 100;
        if (tag === "article") s += 70;
        if (tag === "section") s += 40;
        if (/(main|content|article|body|post)/.test(idc)) s += 35;
        const textLen = (el.innerText || "").trim().length;
        const links = el.querySelectorAll("a").length;
        const buttons = el.querySelectorAll("button,input,select,textarea,[role='button']").length;
        s += Math.min(60, Math.floor(textLen / 80));
        s -= Math.min(20, links * 2);
        s += Math.min(20, buttons * 2);
        return {
            score: s,
            reason: "tag=" + tag + ",text=" + textLen + ",links=" + links + ",controls=" + buttons
        };
    }

    const iframes = q("iframe");
    const interactiveCount = q("a,button,input,select,textarea,[role='button']").filter(visible).length;
    const candidates = [];
    const roots = q("main,[role='main'],article,section,#content,.content,#main,.main,body");
    const seen = new Set();
    for (const el of roots) {
        if (!visible(el)) continue;
        const xp = xpathOf(el);
        if (!xp || seen.has(xp)) continue;
        seen.add(xp);
        const m = score(el);
        candidates.push({
            xpath: xp,
            tag: (el.tagName || "").toLowerCase(),
            score: m.score,
            reason: m.reason
        });
    }
    candidates.sort((a, b) => b.score - a.score);

    const blocked = detectBlocked();
    const structured = structuredArticleMeta();
    const headline = resolveHeadline(structured);
    const published = resolvePublishedAt(structured);
    const canonical = canonicalURL();
    const topCandidate = candidates.length > 0 ? document.evaluate(candidates[0].xpath, document, null, XPathResult.FIRST_ORDERED_NODE_TYPE, null).singleNodeValue : null;
    const textPreview = clipText(topCandidate && topCandidate.innerText, 320);
    const searchResults = extractSearchResults(8);

    const url = window.location.href || "";
    let pageType = "unknown";
    const path = (() => {
        try {
            return new URL(url).pathname.toLowerCase();
        } catch (_) {
            return "";
        }
    })();
    const metaType = (metaByProperty("og:type") || metaByName("og:type")).toLowerCase();
    const articleTagCount = q("article").filter(visible).length;
    const visibleLinkCount = q("a[href]").filter(visible).length;
    const bodyTextLength = normText(document.body && document.body.innerText).length;

    let articleScore = 0;
    let searchScore = 0;
    let newsScore = 0;
    if (metaType === "article") articleScore += 30;
    if (articleTagCount > 0) articleScore += 18;
    if (headline) articleScore += 12;
    if (published.normalized) articleScore += published.confidence >= 0.9 ? 28 : 16;
    if (canonical) articleScore += 4;
    if (textPreview.length >= 220) articleScore += 15;
    if (bodyTextLength >= 1200) articleScore += 20;
    else if (bodyTextLength >= 600) articleScore += 12;
    if (visibleLinkCount <= 40) articleScore += 10;
    else if (visibleLinkCount <= 80) articleScore += 4;
    else articleScore -= 10;
    if (/\/20\d{2}\/\d{1,2}\/\d{1,2}\//.test(path)) articleScore += 10;

    if (structured.type === "newsarticle") newsScore += 45;
    else if (structured.type === "article") newsScore += 10;
    if (published.source === "meta" || published.source === "jsonld") newsScore += 10;
    if (headline && published.normalized && bodyTextLength >= 700) newsScore += 8;

    if (searchResults.length >= 3) searchScore += 35;
    if (/\b(q|query)=/.test(window.location.search)) searchScore += 20;
    if (/(^|\/)search(\/|$)/.test(path)) searchScore += 20;
    if ((path === "/" || path === "") && visibleLinkCount >= 20 && bodyTextLength < 4000) searchScore += 12;
    if (visibleLinkCount >= 60 && bodyTextLength < 5000) searchScore += 10;

    if (blocked.blocked) {
        pageType = "unknown";
    } else if (/(^|\/)(tag|tags)(\/|$)/.test(path)) {
        pageType = "tag";
    } else if (/(^|\/)(topic|topics)(\/|$)/.test(path)) {
        pageType = "topic";
    } else if (/(^|\/)(archive|archives)(\/|$)/.test(path) || (/\/20\d{2}\//.test(path) && !published.normalized && searchScore > articleScore)) {
        pageType = "archive";
    } else if (articleScore >= 55 && newsScore >= 45 && articleScore >= searchScore + 10) {
        pageType = "news_article";
    } else if (articleScore >= 50 && articleScore >= searchScore + 8) {
        pageType = "article";
    } else if (articleScore >= 32 && articleScore > searchScore) {
        pageType = "article_like";
    } else if (searchScore >= 25) {
        pageType = "search";
    } else if ((path === "/" || path === "") && visibleLinkCount >= 20 && bodyTextLength < 4000) {
        pageType = "homepage";
    } else if (visibleLinkCount >= 25 && bodyTextLength < 5000) {
        pageType = "list";
    }

    return JSON.stringify({
        url: url,
        title: document.title || "",
        canonical_url: canonical,
        has_iframe: iframes.length > 0,
        iframe_count: iframes.length,
        interactive_count: interactiveCount,
        page_type: pageType,
        blocked: blocked.blocked,
        block_reason: blocked.reason,
        headline: headline,
        published_at: published.normalized,
        published_at_raw: published.raw,
        published_at_confidence: published.confidence,
        text_preview: textPreview,
        main_candidates: candidates.slice(0, 5)
    });
})();`

const searchResultsJS = `(function() {
    const maxResults = %d;
    const includeDomains = %s;
    const excludeDomains = %s;
    const preferDomains = %s;
    const excludePatterns = %s;

    function q(sel) {
        try {
            return Array.from(document.querySelectorAll(sel));
        } catch (_) {
            return [];
        }
    }

    function normText(value) {
        return String(value || "").replace(/\s+/g, " ").trim();
    }

    function clipText(value, maxChars) {
        const text = normText(value);
        if (text.length <= maxChars) return text;
        return text.slice(0, Math.max(0, maxChars - 1)).trim() + "…";
    }

    function xpathOf(el) {
        if (!el || el.nodeType !== Node.ELEMENT_NODE) return "";
        if (el.id) return "//" + el.tagName.toLowerCase() + "[@id='" + el.id + "']";
        if (el === document.body) return "/html/body";
        const parts = [];
        let node = el;
        while (node && node.nodeType === Node.ELEMENT_NODE && node !== document.body) {
            let i = 1;
            let sib = node.previousElementSibling;
            while (sib) {
                if (sib.tagName === node.tagName) i++;
                sib = sib.previousElementSibling;
            }
            parts.unshift(node.tagName.toLowerCase() + "[" + i + "]");
            node = node.parentElement;
        }
        return "/html/body/" + parts.join("/");
    }

    function normalizeDomain(value) {
        return normText(value).toLowerCase().replace(/^https?:\/\//, "").replace(/^www\./, "").replace(/\/.*$/, "");
    }

    function hostMatches(host, domains) {
        return domains.some((domain) => host === domain || host.endsWith("." + domain));
    }

    function normalizePublishedAt(raw) {
        const text = normText(raw);
        if (!text) return "";
        let m = text.match(/^(\d{4})[-\/\.](\d{1,2})[-\/\.](\d{1,2})$/);
        if (m) {
            return m[1] + "-" + m[2].padStart(2, "0") + "-" + m[3].padStart(2, "0");
        }
        const parsed = new Date(text);
        if (!Number.isNaN(parsed.getTime()) && /\d{4}/.test(text)) {
            return parsed.toISOString();
        }
        return text;
    }

    function blockedState() {
        const joined = clipText(document.title + "\n" + (document.body && document.body.innerText || ""), 2000).toLowerCase();
        if (/captcha|verify you are human|are you human|security check|challenge required/.test(joined)) {
            return { blocked: true, reason: "captcha" };
        }
        if (/checking your browser|attention required|cloudflare|enable javascript and cookies to continue/.test(joined)) {
            return { blocked: true, reason: "interstitial" };
        }
        if (/please wait|just a moment|please stand by|しばらくお待ちください|アクセスを確認しています|verification in progress/.test(joined)) {
            return { blocked: true, reason: "waiting_page" };
        }
        return { blocked: false, reason: "" };
    }

    function detectEngine(host) {
        if (/google\./.test(host)) return "google";
        if (/bing\.com$/.test(host)) return "bing";
        if (/perplexity\.ai$/.test(host)) return "perplexity";
        return "unknown";
    }

    function isBadHref(rawHref) {
        if (!rawHref) return true;
        let parsed;
        try {
            parsed = new URL(rawHref, window.location.href);
        } catch (_) {
            return true;
        }
        if (!/^https?:$/i.test(parsed.protocol)) return true;
        const host = normalizeDomain(parsed.hostname);
        if (host.endsWith("google.com") || host.endsWith("google.co.jp")) return true;
        return false;
    }

    function resultRoot(el) {
        return el.closest("#search .g, #search .Gx5Zad, #search .MjjYud, #search [data-snc], #search [data-hveid], .b_algo, article, .result") || el.parentElement;
    }

    function snippetText(root) {
        const selectors = [".VwiC3b", ".yXK7lf", ".GI74Re", ".aCOpRe", ".st", ".s3v9rd"];
        for (const sel of selectors) {
            const text = clipText(root && root.querySelector(sel) && root.querySelector(sel).innerText, 280);
            if (text) return text;
        }
        return clipText(root && root.innerText, 280);
    }

    function sourceText(root, href) {
        const selectors = ["cite", ".VuuXrf", ".MUxGbd", ".UPmit", ".b_tpcn"];
        for (const sel of selectors) {
            const text = normText(root && root.querySelector(sel) && root.querySelector(sel).innerText);
            if (text) return text;
        }
        try {
            return normalizeDomain(new URL(href, window.location.href).hostname);
        } catch (_) {
            return "";
        }
    }

    function detectPublishedAt(root) {
        if (!root) return { raw: "", normalized: "", confidence: 0 };
        const timeEl = root.querySelector("time[datetime], time");
        if (timeEl) {
            const raw = normText(timeEl.getAttribute("datetime") || timeEl.innerText || timeEl.textContent);
            if (raw) {
                return { raw: raw, normalized: normalizePublishedAt(raw), confidence: timeEl.getAttribute("datetime") ? 0.9 : 0.7 };
            }
        }
        const text = normText(root.innerText);
        const match = text.match(/\b(\d{4}[\/\.-]\d{1,2}[\/\.-]\d{1,2})\b/);
        if (match) {
            return { raw: match[1], normalized: normalizePublishedAt(match[1]), confidence: 0.55 };
        }
        return { raw: "", normalized: "", confidence: 0 };
    }

    const blocked = blockedState();
    let host = "";
    try {
        host = normalizeDomain(new URL(window.location.href).hostname);
    } catch (_) {
        host = "";
    }

    const query = (() => {
        try {
            const url = new URL(window.location.href);
            return normText(url.searchParams.get("q") || url.searchParams.get("query"));
        } catch (_) {
            return "";
        }
    })() || normText(document.querySelector('input[name="q"]') && document.querySelector('input[name="q"]').value);

    const results = [];
    const seen = new Set();
    const anchors = q("#search a[href], .b_algo a[href], article a[href], a[href]");

    for (const anchor of anchors) {
        const href = normText(anchor.href || anchor.getAttribute("href"));
        if (isBadHref(href)) continue;
        const title = normText((anchor.querySelector("h3") && anchor.querySelector("h3").innerText) || anchor.getAttribute("aria-label") || anchor.innerText);
        if (!title || title.length < 4) continue;

        const root = resultRoot(anchor);
        const rootText = normText(root && root.innerText);
        if (/people also ask|related searches|images for|videos/i.test(rootText)) continue;
        if (seen.has(href)) continue;

        let hrefHost = "";
        try {
            hrefHost = normalizeDomain(new URL(href, window.location.href).hostname);
        } catch (_) {
            hrefHost = "";
        }
        if (includeDomains.length > 0 && !hostMatches(hrefHost, includeDomains.map(normalizeDomain))) continue;
        if (excludeDomains.length > 0 && hostMatches(hrefHost, excludeDomains.map(normalizeDomain))) continue;

        const snippet = snippetText(root);
        const source = sourceText(root, href);
        const joined = [title, snippet, source, href].map((v) => normText(v).toLowerCase()).join("\n");
        if (excludePatterns.some((pattern) => normText(pattern) && joined.includes(normText(pattern).toLowerCase()))) continue;

        seen.add(href);
        const published = detectPublishedAt(root);
        results.push({
            rank: results.length + 1,
            title: title,
            href: href,
            domain: hrefHost,
            snippet: snippet,
            source: source,
            xpath: xpathOf(anchor),
            published_at: published.normalized,
            published_at_raw: published.raw,
            published_at_confidence: published.confidence
        });
        if (results.length >= maxResults) break;
    }

    const prefer = preferDomains.map(normalizeDomain);
    results.sort((a, b) => {
        const aPreferred = hostMatches(a.domain || "", prefer) ? 1 : 0;
        const bPreferred = hostMatches(b.domain || "", prefer) ? 1 : 0;
        if (aPreferred !== bPreferred) return bPreferred - aPreferred;
        return a.rank - b.rank;
    });
    results.forEach((item, index) => {
        item.rank = index + 1;
    });

    return JSON.stringify({
        url: window.location.href || "",
        title: document.title || "",
        engine: detectEngine(host),
        query: query,
        page_type: results.length > 0 || query ? "search" : "unknown",
        blocked: blocked.blocked,
        block_reason: blocked.reason,
        results: results
    });
})();`
