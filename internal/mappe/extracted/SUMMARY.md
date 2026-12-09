# Mappe template extraction (`src/lib/mappe.ts`)

Source: `renderClassic`, `renderModern`, `renderDark`, `renderFolio`, `renderStage`, `renderNord`, `renderMono`.

CSS files in this directory: `classic.css`, `modern.css`, … — each is **`fontFaceCss()` + `SHARED_BASE` + `REF_CSS` + `CRT_CSS` + template-specific rules** (font stacks expanded as in TS).

`renderMappeHtml()` appends **`clientScripts(token, preview)`** before `</body></html>` (copy-to-clipboard + optional dwell analytics + CRT wiring). Templates return only through `</body>` is not closed — scripts are injected externally.

---

## Shared rendering pipeline

| Helper | Role |
|--------|------|
| `enabledOrder(sections)` | Enabled section IDs in config order |
| `renderOrdered(sections, blocks)` | Concatenate `blocks[id]` for each enabled ID |
| `on(sections, id)` | Section enabled flag |
| `isHeroEmbeddedPhoto(sections, hasPhoto)` | Photo in hero when `photo` immediately follows `header` |
| `bioParts(snapshot)` | Splits `shortBio` / `headline` into `heroLead`, `heroIntro`, `bioBody`, `quote` (classic quote block only) |
| `timeline(careers)` | `.timeline-list` > `.entry` articles with `time`, badges, employer, role, location, description |
| `skillsChipsHtml(skills)` | `.skills-grid` > `.skill-chip` |
| `contactDetailsHtml(...)` | email/phone rows + address + vCard + `networkLinks()` |
| `photoHtml(..., className)` | `<img>` — preview uses SVG data URI |
| `videoHtml(...)` | Plain `<video>` if `videoCrt === false`; else fixed CRT widget (`data-crt`, `.crt-*`) |
| `documentsListHtml(...)` | `.doc-grid` / `.doc-item` with Ansehen/Download |
| `referencesHtml(...)` | `.ref-grid` / `.ref-card` (uses `REF_CSS`) |
| `headMeta(snapshot, token, appUrl, preview)` | charset, viewport, robots, OG, title |
| `mappeFooterHtml(name, templateLabel, appUrl)` | `<footer>` + `.privacy-note` |
| `clientScripts(token, preview)` | Copy handler; preview skips dwell; always includes `crtScript()` |
| `anchorNavHtml(snapshot, extras)` | Nav links in **section order** (#profil, #kompetenzen, …) |
| `quickDocButtons(docs)` | Up to 2 doc CTA links in hero |
| `printButtonHtml(class)` | Print button (classic/dark/stage/nord) |

### Shared CSS constants (prepended to every template)

- **`fontFaceCss()`** — Inter 400/600/700/800 + Space Grotesk 500/600/700/800 from `/fonts/*.woff2`
- **`SHARED_BASE`** — reset, skills/doc/career/photo/privacy utilities, featured/degree modifiers, **print** overrides
- **`REF_CSS`** — reference cards (`.ref-grid`, `.ref-card`, …)
- **`CRT_CSS`** — fixed mini CRT player; scales on hover; static on small screens

### Font stacks (in template CSS)

```text
FONT_STACK_SANS  = 'Inter','Segoe UI',system-ui,-apple-system,Roboto,Helvetica,Arial,sans-serif
FONT_STACK_HEAD  = 'Space Grotesk','Inter','Segoe UI',system-ui,-apple-system,sans-serif
FONT_STACK_MONO  = ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace
```

### Default section IDs (order in `DEFAULT_SECTIONS`)

`header` → `photo` → `bio` → `skills` → `career` → `references` → `video` → `documents` → `contact`

---

## Machine-readable summary

```json
{
  "cssComposition": "fontFaceCss + SHARED_BASE + REF_CSS + CRT_CSS + templateSpecific",
  "templates": {
    "classic": {
      "label": "Editorial",
      "topbar": true,
      "navSource": "custom inline (same anchors as anchorNavHtml)",
      "layout": "single column main; sticky topbar; ink hero + paper sections",
      "hero": {
        "tag": "section.hero#start",
        "grid": "div.hero-grid | hero-grid.single",
        "photo": "div.hero-art > img.hero-photo if embedded; else section.standalone-photo",
        "footer": "div.hero-foot (city|name, headline, year)"
      },
      "sectionWrapper": "section.section (+ profile|timeline|video-band)",
      "sectionGrid": "190px section-no + section-content",
      "sectionNumbering": "nextNo: \"01 / PROFIL\" (uppercase labels)",
      "careerRenderer": "timeline()",
      "contact": "section.contact#kontakt (dark ink band); contactDetailsHtml; contact-bottom",
      "buttons": "button primary | secondary | outline-dark",
      "uniqueClasses": ["dark-eyebrow", "bodycopy", "quote", "hero-foot", "section-no", "hero-art", "standalone-photo"],
      "cssFile": "classic.css",
      "cssVars": ["--ink", "--paper", "--muted", "--lime", "--accent", "--orange", "--line"]
    },
    "modern": {
      "label": "Studio",
      "topbar": false,
      "layout": "sand hero + centered blocks max-width 1180px",
      "hero": {
        "tag": "section.hero",
        "grid": "div.hero-inner | hero-inner.single",
        "photo": "div.photo-wrap > img.photo"
      },
      "sectionWrapper": "section.block | section.skills-block (career)",
      "careerRenderer": "inline skill-card grid (.cards 2-col), not timeline",
      "contact": "section.contact-block#kontakt",
      "buttons": "btn | btn ghost",
      "uniqueClasses": ["hero-inner", "photo-wrap", "skills-block", "cards", "skill-card", "card-top", "idx", "contact-block"],
      "cssFile": "modern.css",
      "cssVars": ["--ink", "--paper", "--sand", "--lime", "--accent", "--muted", "--line"]
    },
    "dark": {
      "label": "Signal",
      "topbar": true,
      "navSource": "anchorNavHtml",
      "mainId": "start",
      "layout": "dark bg #121820; hero on --ink with lime radial",
      "hero": {
        "tag": "section.hero > div.inner",
        "grid": "div.hero-row | hero-row.single",
        "photo": "img.photo | photo photo-left (standalone in section.section)"
      },
      "sectionWrapper": "section.section > div.inner",
      "sectionNumbering": "nextNo: \"01 / Profil\" (mixed case)",
      "careerRenderer": "timeline()",
      "contact": "section.contact#kontakt (bg #0d1218)",
      "buttons": "btn | btn ghost + print",
      "uniqueClasses": ["hero-row", "dot"],
      "cssFile": "dark.css",
      "cssVars": ["--bg", "--ink", "--fg", "--muted", "--lime", "--accent", "--orange", "--line"]
    },
    "folio": {
      "label": "Folio",
      "topbar": false,
      "layout": "pinesaside: div.shell = aside.side (sticky) + main.main",
      "hero": "No hero section — header lives in aside: h1, side-lead",
      "photo": "Always in aside (or .mark initials placeholder)",
      "contact": "aside.side-contact (city, mail, phone, vCard, networkLinks) — NOT contactDetailsHtml",
      "mainSections": "Only bio, skills, career, references, video, documents (header/photo/contact omitted from mainBlocks)",
      "sectionOrder": "renderOrdered(sections, mainBlocks) — header/photo/contact IDs produce empty strings in main",
      "careerRenderer": "timeline()",
      "sectionWrapper": "main.main > section (no id on most; #referenzen on refs)",
      "buttons": "btn | btn outline (docs in main)",
      "uniqueClasses": ["shell", "side", "mark", "side-lead", "side-contact", "main"],
      "cssFile": "folio.css",
      "cssVars": ["--ink", "--paper", "--lime", "--accent", "--muted", "--line"]
    },
    "stage": {
      "label": "Stage",
      "topbar": true,
      "navSource": "anchorNavHtml",
      "mainId": "start",
      "layout": "warm dark #140f12; orange accent; .spot radial in hero",
      "hero": {
        "tag": "section.hero",
        "decor": "div.spot",
        "grid": "div.inner.hero-grid",
        "photo": "div.hero-photo-wrap > img.photo",
        "extra": "p.tag from snapshot.headline"
      },
      "sectionWrapper": "section.block | section.block.dark (career)",
      "sectionNumbering": "nextNo: \"01 · Profil\" (middle dot ·)",
      "careerRenderer": "acts > act with span.num (index), not timeline",
      "contact": "section.contact#kontakt gradient",
      "buttons": "btn (orange) | btn ghost + print",
      "uniqueClasses": ["spot", "tag", "hero-photo-wrap", "acts", "act", "num", "block.dark"],
      "cssFile": "stage.css",
      "cssVars": ["--bg", "--fg", "--orange", "--accent", "--lime", "--muted", "--line"]
    },
    "nord": {
      "label": "Nord",
      "topbar": "header.top (not topbar): brand square + nav + top-meta (city · mailto)",
      "navSource": "anchorNavHtml",
      "layout": "light #f5f7f8; navy accents; max-width 1200px rows",
      "hero": {
        "tag": "section.hero#start | hero.single",
        "grid": "2-col hero (text + photo); no inner wrapper"
      },
      "sectionWrapper": "section.grid-sec (+ video-band)",
      "sectionLabel": "div.label — numeric \"01\" only via nextNo()",
      "contact": "section.contact#kontakt (same grid-sec columns)",
      "careerRenderer": "timeline()",
      "photoAspect": "4/5 in CSS",
      "buttons": "btn navy | btn ghost + print",
      "uniqueClasses": ["top", "top-meta", "grid-sec", "label"],
      "cssFile": "nord.css",
      "cssVars": ["--bg", "--ink", "--navy", "--accent", "--muted", "--line"]
    },
    "mono": {
      "label": "Mono",
      "topbar": false,
      "layout": "brutalist; body font mono; lime on #0a0c0b",
      "hero": {
        "tag": "section.hero > div.inner.hero-grid",
        "eyebrow": "// city or bewerbungsmappe",
        "h1": "span on last name (not em)"
      },
      "sectionWrapper": "section.sec (+ sec contact)",
      "sectionNumbering": "nextNo: \"01_profil\" (underscore, lowercase)",
      "careerRenderer": "div.log > article.row with div.when",
      "contact": "section.sec.contact#kontakt",
      "buttons": "btn lime filled | btn ghost",
      "uniqueClasses": ["sec", "log", "row", "when"],
      "cssFile": "mono.css",
      "cssVars": ["--bg", "--fg", "--lime", "--accent", "--dim", "--line"]
    }
  }
}
```

---

## Per-template detail

### 1. Classic (`renderClassic`) — Editorial

**Layout**

- Optional **sticky `header.topbar`**: initials brand with red `.` → `nav` (only if `header` enabled and nav non-empty).
- **`main`**: all sections via `renderOrdered`.
- **Hero**: full-width **ink** (`#17202b`) band; 2-col `hero-grid` (text | `hero-art` photo); `hero-foot` meta row.
- **Body sections**: 2-column **editorial grid** — left `section-no`, right `section-content`.
- **Contact**: full-width dark `section.contact` (not in sidebar).

**Hero structure**

```html
<section class="hero" id="start">
  <div class="hero-grid[ single]">
    <div> eyebrow, h1 (br + em last name + span.dot), lead, intro, actions </div>
    <div class="hero-art"><img class="hero-photo" …/></div>  <!-- if embedded photo -->
  </div>
  <div class="hero-foot">…</div>
</section>
```

**Section order (typical IDs)**

`header` → `photo` (standalone) → `bio` `#profil` → `skills` `#kompetenzen` → `career` `#weg` → `references` `#referenzen` → `video` `#video` → `documents` `#dokumente` → `contact` `#kontakt`

**Distinctive**

- Only classic uses **`quote`** from `claimQuote` / bio regex.
- **`button`** classes (not `btn`); doc secondary = `button outline-dark`.
- Classic includes **`printButtonHtml`** in hero.
- Bio uses `bodycopy`; hero uses `intro` (not `copy`).

---

### 2. Modern (`renderModern`) — Studio

**Layout**

- No topbar — linear scroll.
- **Hero**: `background: var(--sand)`; `hero-inner` 1.2/0.8 grid, photo in `photo-wrap`.
- **Content**: `section.block` centered (`max-width: 1180px`).
- **Career**: dedicated **`section.skills-block`** (sand background) with **2×2 `skill-card`** grid (dark cards on sand).

**Career HTML** (not `timeline`)

- `article.skill-card` with `card-top` → `idx` (01…) + `time`, badges, h3, role, desc.

**Contact**

- `section.contact-block#kontakt` — ink background, same details helper as others.

**Photo standalone**

- `section.block` with `photo photo-standalone`.

---

### 3. Dark (`renderDark`) — Signal

**Layout**

- Sticky **`topbar`** (lime brand, uppercase nav).
- **`main#start`**.
- Hero: `section.hero` → `inner` → **`hero-row`**; background radial lime on `--ink`.
- Sections: `section.section` + `inner` wrapper (consistent max-width).

**Hero name**

- `h1` with `<br/>` and **`<span>`** last name (lime), not italic `em`.

**Section numbering**

- Eyebrow = `nextNo("Profil")` → `01 / Profil`.

**Contact**

- `section.contact#kontakt`, `background:#0d1218`; orange `.dot` on h2.

---

### 4. Folio (`renderFolio`) — Split sidebar

**Layout**

```html
<div class="shell">
  <aside class="side">…photo/mark, h1, side-contact…</aside>
  <main class="main">…ordered main blocks…</main>
</div>
```

**Sidebar (`aside.side`)**

- Photo **or** lime **`div.mark`** initials.
- If `header` enabled: `h1` + `side-lead`.
- If `contact` enabled: **`side-contact`** — city, email, phone, vCard, vertical **`network-links`** (no copy buttons / full address block from `contactDetailsHtml`).

**Main column**

- `renderOrdered(snapshot.sections, mainBlocks)` where `mainBlocks` **excludes** `header`, `photo`, `contact`.
- Each block: plain `<section>` with eyebrow + h2; bottom borders between sections.

**No** `isHeroEmbeddedPhoto` — photo always in sidebar when `photo` section enabled.

---

### 5. Stage (`renderStage`)

**Layout**

- Topbar like dark (brand orange).
- Hero: **`div.spot`** orange glow (aria-hidden); `inner hero-grid`; optional **`p.tag`** = raw `snapshot.headline`.
- `heroLead` skipped in hero when identical to `headline` (tag shows headline).

**Career**

- `section.block.dark` → `div.acts` → `article.act` with orange **`span.num`**.

**Section IDs**

- Same anchor pattern as dark (`#profil`, `#weg`, …).

---

### 6. Nord (`renderNord`)

**Layout**

- **`header.top`**: square `brand`, `nav`, **`top-meta`** (city + mailto link if contact on).
- **Hero** is first item in `main` (or after top): `section.hero#start` — 2-col, `hero.single` without photo column.
- All content **`section.grid-sec`**: 120px **`label`** | content column.
- **Contact** reuses grid layout: `section.contact` with `label` "Kontakt".

**Labels**

- Auto-increment `01`, `02`, … per rendered section (not spelled-out names in label).

**Network links**

- White cards, navy `network-mark` (not lime).

---

### 7. Mono (`renderMono`)

**Layout**

- No topbar.
- **`body`** uses **mono** stack; prose `copy`/`lead` still **sans** in places.
- Sections: **`section.sec`** + `inner`.
- Career: **`div.log`** / **`article.row`** / **`div.when`** (dashed borders).

**Eyebrow**

- `// slug` comment style.

**Contact**

- `section.sec.contact#kontakt`; dashed network borders.

---

## HTML wrapper (all templates)

```html
<!DOCTYPE html>
<html lang="de">
<head>
  {headMeta}
  <style>{composed CSS}</style>
</head>
<body>
  {optional topbar/top}
  {main or shell}
  {mappeFooterHtml}
  {clientScripts appended by renderMappeHtml}
```

## Section gating

Each block is empty string when: section disabled, missing data (no bio body, no skills, no docs, no video, no refs), or folio main omitting header/photo/contact keys.

## CRT / video

When `videoCrt !== false` (default), `videoHtml` injects **fixed** `.crt` widget; section still gets `video-band` class where defined. Non-CRT mode: plain `<video controls>` or preview placeholder paragraph.

---

*Generated for Go port parity — compare rendered HTML against Next `renderMappeHtml` with same `MappeSnapshot`.*