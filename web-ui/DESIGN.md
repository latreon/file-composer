---
name: File Compressor
description: Drop one file, pick a format, see the proof of the smaller size, set against Turner's The Fighting Temeraire.
colors:
  paper: "#f2f0e8"
  surface: "#fbfaf5"
  ink: "#11120f"
  muted: "#5f6057"
  accent: "#9a4f22"
  danger: "#a32d26"
  paper-dark: "#11120f"
  surface-dark: "#1a1b16"
  ink-dark: "#f2f0e8"
  muted-dark: "#a5a69b"
  accent-dark: "#e5ac82"
  danger-dark: "#f08a7a"
  painting-ink: "#f8f3ea"
  painting-accent: "#f0c19c"
typography:
  display:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "clamp(2.75rem, 6.4vw, 5.25rem)"
    fontWeight: 500
    lineHeight: 0.98
    letterSpacing: "-0.03em"
  headline:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "24px"
    fontWeight: 500
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "20px"
    fontWeight: 500
    letterSpacing: "-0.01em"
  body:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 400
  label:
    fontFamily: "Schibsted Grotesk, system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 500
  numeric:
    fontFamily: "Spline Sans Mono, ui-monospace, monospace"
    fontSize: "22px"
    fontWeight: 500
    fontFeature: "tnum"
rounded:
  md: "8px"
  panel: "14px"
  full: "9999px"
spacing:
  panel-pad: "20px"
  panel-pad-sm: "32px"
  row-y: "14px"
components:
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.paper}"
    rounded: "{rounded.full}"
    padding: "12px 24px"
    typography: "{typography.body}"
  button-quiet:
    textColor: "{colors.muted}"
    rounded: "{rounded.full}"
    padding: "12px 16px"
  format-pill:
    textColor: "{colors.muted}"
    rounded: "{rounded.full}"
    padding: "8px 16px"
  format-pill-selected:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.accent}"
  tool-panel:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.panel}"
    padding: "32px"
  drop-zone:
    backgroundColor: "{colors.paper}"
    rounded: "{rounded.md}"
    padding: "40px"
---

# Design System: File Compressor

## Overview

**Creative North Star: "The Proof Sheet"**

A single tool panel rests on a painted sky. The painting (Turner, The Fighting Temeraire, 1839, public domain) is the only picture and carries the first viewport; the panel below does the work and shows its result as evidence: the original size struck through, the new size in copper, the bytes saved ticking up. Light and dark follow the system setting through CSS variables.

Warm paper neutrals, one copper accent, no gradients on type, no emoji. The page is one short screen, not a scroll.

**Key Characteristics:**
- Interactive-proof family with a painted-image helper
- One copper accent; ink-filled pill buttons
- Numbers in mono with tabular figures
- Motion is a reveal and a count, never decoration

## Colors

Warm bone paper and near-black ink, with a single burnt copper that flips lighter in dark mode.

### Primary
- **Temeraire Copper** (#9a4f22 light, #e5ac82 dark): the one accent. Result size, progress bar fill, selected format pill (12% tint, 50% ring), focus ring, selection tint (28%).

### Neutral
- **Bone Paper** (#f2f0e8 / #11120f dark): page background, theme-color.
- **Panel Surface** (#fbfaf5 / #1a1b16 dark): tool panel.
- **Ink** (#11120f / #f2f0e8 dark): text, primary button fill.
- **Muted Ink** (#5f6057 / #a5a69b dark): secondary text, labels, unselected pills.
- **Rule Line** (ink at 10 to 15% alpha): row dividers, pill rings, bar tracks.
- **Alarm Red** (#a32d26 / #f08a7a dark): errors only, at 10% tint background.
- **Painting Ink** (#f8f3ea) and **Painting Glow** (#f0c19c): text laid over the painting; same in both modes.

### Named Rules
**The One Copper Rule.** Copper marks what changed (the new size, the progress, the choice). Never use it for decoration.
**The Full Window Rule.** The painting is fixed behind the whole window in both modes. A dark scrim (60% at the top, 22% in the middle, 70% at the bottom) keeps the headline and footer readable, and `html` uses the painting's darkened average `rgb(74 69 58)` while the image loads or if it fails.

## Typography

**Display and Body Font:** Schibsted Grotesk (system-ui fallback)
**Numeric Font:** Spline Sans Mono (ui-monospace fallback), always with `tabular-nums`

**Character:** A humane grotesk for words, a mono only where digits must line up.

### Hierarchy
- **Display** (500, clamp(2.75rem, 6.4vw, 5.25rem), 0.98, -0.03em): hero headline, balanced, two rising lines.
- **Headline** (500, 24px / 22px, -0.02em): panel and result headings.
- **Title** (500, 20px, -0.01em; 17px 600 for the wordmark): sub-headings.
- **Body** (400, 15px; 14px for helper text; 16px filenames): standard reading, max 52ch for intro.
- **Label** (500, 13px): form legends, footer.
- **Numeric** (mono 500 22px for the result; 13px and 12px for sizes in rows): sizes and counters.

### Named Rules
**The Digits Are Mono Rule.** Every byte size and counter is Spline Sans Mono, tabular. Words never are.

## Layout

One column, centered. Panel max-width 880px, hero container 1120px, header 928px. Page gutters 20px (px-5), 24 to 32px from `sm`. The page is one `100dvh` column (nav, headline, panel centered in the remaining space, footer) and fits without scrolling from 700px window height up; spacing uses `vh` clamps for that. The nav holds the 32px bar mark, name and tagline on the left and a ringed GitHub pill on the right. The footer is one row above a hairline (`painting-ink` at 18%): copyright left, "Built with Go and Next.js" right, stacked and centered on phones. Hero top margin `clamp(8px, 2.6vh, 48px)`, headline `clamp(2.5rem, min(6.4vw, 8.5vh), 5.25rem)`. While a result shows, the subline hides. Result rows are a `7rem / 1fr` grid with `clamp(8px, 1.5vh, 14px)` vertical padding, divided by 10% ink hairlines. Format pills wrap with 6px gaps. Primary actions stack below `sm` (640px) and sit in a row above it. Designed to hold at 390px.

## Elevation & Depth

Mostly tonal: panel surface against paper, hairline rings at 10% ink. One soft shadow lifts the tool panel.

### Shadow Vocabulary
- **Tool panel** (`0 1px 0 rgb(255 255 255 / 0.05) inset, 0 28px 64px -28px rgb(17 18 15 / 0.42)`): the panel only.

### Named Rules
**The One Lift Rule.** Only the tool panel is lifted. Rows, pills and the drop zone stay flat.

## Shapes

Radius 8px for things inside the panel (drop zone, error notice), 14px for the panel itself. Pills (`9999px`) only for buttons, format choices and progress bars.

## Components

- **Primary button:** ink fill, paper text, 15px 500, 12px 24px padding, pill. Hover opacity 0.85, active scale 0.98, 150ms out-expo.
- **Quiet button:** muted text, no fill, turns ink on hover.
- **Format pill:** radio under the hood, 14px 500, 1px inset ring at 15% ink; hover ring copper 40%; checked copper text, 12% copper fill, 50% ring. Focus: 2px copper outline, 2px offset.
- **Drop zone:** paper at 70%, 8px radius, 1px inset ring at 10% ink, 40px padding.
- **Progress:** 3px track at 10% ink with a copper sweep (1.4s, `cubic-bezier(0.65,0,0.35,1)`, infinite) while compressing.
- **Result proof:** original size mono muted with line-through; new size mono 22px copper; copper bar on an 8px track shrinks to the size ratio.
- **Focus:** 2px copper outline, 3px offset on everything.

## Motion

Easing is `cubic-bezier(0.16, 1, 0.3, 1)` (out-expo) throughout. Painting unblurs on load (1.8s, blur 16px and scale 1.05 to rest). Header, headline lines and panel rise 16px in 0.9s, delays 100, 250, 360, 560ms. Result: After counts down and Saved counts up over 1.2s; copper bar shrinks over 1.2s (150ms delay). Under `prefers-reduced-motion` animation and transition durations drop to 0.01ms.

## Do's and Don'ts

### Do
- Use copper only for changed or chosen state.
- Put every number in the mono face with tabular figures.
- Keep the painting as the only image, fixed behind the whole window.
- Respect both schemes by using the CSS variables, never literal hex in components.

### Don't
- Don't add a second accent, gradient type, or emoji icons.
- Don't use Inter, Geist or a serif display; rejected in the direction.
- Don't make equal-weight format cards; formats are pills.
- Don't lift anything but the tool panel.
