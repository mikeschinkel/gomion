# Bubble Tea Emoji Width Alignment Issue

## The Problem

When rendering a list modal with items containing emoji prefixes, the visual alignment breaks despite all width calculations being correct.

**Example items:**
```
👤 Commit Batch #1
✨ Recommendation: 6 commits
```

**Expected behavior:** Both lines should align to the same visual width, with the selected item's reverse-video background extending to match the longer item.

**Actual behavior:** The first line appears visually shorter than the second line, even though our code calculates them to be the same width.

---

## The Root Cause: Terminal Emoji Width Mismatch

### Unicode East Asian Width

Unicode Standard Annex #11 defines "East Asian Width" properties for characters:

| Property | Meaning | Cell Width |
|----------|---------|------------|
| N (Neutral) | Not East Asian | 1 cell |
| Na (Narrow) | Narrow | 1 cell |
| W (Wide) | Wide | 2 cells |
| F (Fullwidth) | Fullwidth | 2 cells |
| H (Halfwidth) | Halfwidth | 1 cell |
| A (Ambiguous) | Context-dependent | 1 or 2 cells |

### The Specific Emojis

| Emoji | Codepoint | Unicode Name | East Asian Width |
|-------|-----------|--------------|------------------|
| 👤 | U+1F464 | Bust in Silhouette | Neutral (N) |
| ✨ | U+2728 | Sparkles | Neutral (N) |

Both emojis are classified as "Neutral" in the Unicode standard. However:

1. **`ansi.StringWidth()` (from charmbracelet/x/ansi)** uses wcwidth-style lookup tables that may classify these as 2-cell wide characters based on emoji presentation rules.

2. **The terminal** makes its OWN rendering decision based on:
   - The terminal emulator's font
   - The terminal's wcwidth implementation
   - The terminal's Unicode version support
   - macOS/Linux text rendering subsystem
   - User font settings and DPI scaling

### The Mismatch

```
What ansi.StringWidth() reports:
  "👤 Commit Batch #1"           → 18 columns (assuming 👤 = 2 cols)
  "✨ Recommendation: 6 commits" → 28 columns (assuming ✨ = 2 cols)

What the terminal MIGHT render:
  "👤 Commit Batch #1"           → 17 columns (if 👤 = 1 col)
  "✨ Recommendation: 6 commits" → 28 columns (if ✨ = 2 cols)
```

If we pad item 1 with 10 spaces (28 - 18 = 10) based on `ansi.StringWidth()`:
- Our calculation: 18 + 10 = 28 columns (equal to item 2)
- Terminal reality: 17 + 10 = 27 columns (1 less than item 2)

**Result: Visual misalignment of 1 character.**

---

## Why Each Fix Attempt Failed

### Attempt 1: Use `ansi.StringWidth()` Instead of Rune Count

```go
// Before: wrong
labelWidth := len([]rune(label))

// After: still wrong
labelWidth := ansi.StringWidth(label)
```

**Why it failed:** `ansi.StringWidth()` returns a value based on Unicode tables, but those tables don't match what the specific terminal actually renders. The library and the terminal disagree on emoji widths.

### Attempt 2: Manual Padding with `padLabel()`

```go
func (m ListModel[T]) padLabel(label string) string {
    labelWidth := ansi.StringWidth(label)
    if labelWidth >= m.labelWidth {
        return label
    }
    padding := strings.Repeat(" ", m.labelWidth-labelWidth)
    return label + padding
}
```

**Why it failed:** Same underlying issue. We calculate padding based on `ansi.StringWidth()`, but if that doesn't match terminal rendering, the padding amount is wrong.

### Attempt 3: Two-Phase Rendering (Measure Then Pad)

```go
// Phase 1: Build all lines, measure max width
for each item {
    lineWidth := ansi.StringWidth(prefix + styledText + suffix)
    maxLineWidth = max(maxLineWidth, lineWidth)
}

// Phase 2: Pad each line to maxLineWidth
for each line {
    paddingNeeded := maxLineWidth - currentWidth
    // Add padding...
}
```

**Why it failed:** We're still using `ansi.StringWidth()` to measure. If it reports both lines as equal width (e.g., both 46 columns), we add zero padding. But if the terminal renders them at different widths, they still misalign.

**Debug output confirmed:**
```
Item 0: ansiWidth=18, labelWidth=28
Item 1: ansiWidth=28, labelWidth=28
Line 0 width: 46
Line 1 width: 46
```

Both lines measure as 46 columns. Yet visually, they're different widths.

### Attempt 4: Avoid lipgloss Width() Since It Uses Rune Count

The WHAT_WE_HAVE_LEARNED.md document correctly identifies that `lipgloss.Width()` uses rune count, not display width. But avoiding it doesn't help because the replacement (`ansi.StringWidth()`) has its own terminal mismatch problem.

---

## Why This Problem Is Fundamentally Unsolvable (In The General Case)

### There Is No Universal Width Oracle

There is **no programmatic way** to ask a terminal "how many columns wide will this character render?" The terminal doesn't expose this information. We can only:

1. Use Unicode tables (which may not match the terminal)
2. Use wcwidth libraries (which may not match the terminal)
3. Use empirical testing (fragile, per-terminal, per-font)

### Terminals Vary Wildly

| Terminal | Platform | 👤 Width | ✨ Width |
|----------|----------|----------|----------|
| Terminal.app | macOS | 1 or 2? | 1 or 2? |
| iTerm2 | macOS | 1 or 2? | 1 or 2? |
| VS Code Terminal | Cross-platform | 1 or 2? | 1 or 2? |
| Windows Terminal | Windows | 1 or 2? | 1 or 2? |
| GNOME Terminal | Linux | 1 or 2? | 1 or 2? |
| Alacritty | Cross-platform | 1 or 2? | 1 or 2? |

The width depends on:
- Terminal version
- Font being used
- Unicode version the terminal supports
- Whether emoji presentation selectors are present
- OS text rendering engine

### The wcwidth Fragmentation

Different systems have different wcwidth implementations:

- **glibc wcwidth**: Based on Unicode version X
- **musl wcwidth**: Based on Unicode version Y
- **macOS wcwidth**: Apple's implementation
- **Go's unicode tables**: Based on Unicode version Z
- **charmbracelet/x/ansi**: Its own tables

None of these are guaranteed to match what your specific terminal renders.

---

## Possible Solutions

### Solution 1: Don't Use Emojis (Recommended)

Replace emojis with ASCII indicators:

```go
// Instead of: "👤 Commit Batch #1"
// Use:        "[U] Commit Batch #1"

// Instead of: "✨ Recommendation: 6 commits"
// Use:        "[R] Recommendation: 6 commits"
```

**Pros:**
- 100% reliable across all terminals
- No width calculation issues
- Clear and professional

**Cons:**
- Less visually appealing
- Loses the visual distinction emojis provide

### Solution 2: Use Single-Cell Symbols

Use Unicode symbols that are reliably single-cell:

```go
// Use dingbats or symbols
"● Commit Batch #1"        // Bullet (U+25CF)
"★ Recommendation: ..."    // Star (U+2605)

// Or box-drawing
"■ Commit Batch #1"        // Black Square (U+25A0)
"◆ Recommendation: ..."    // Diamond (U+25C6)
```

**Pros:**
- More visual than ASCII
- More likely to be consistent

**Cons:**
- Still depends on font/terminal
- May not be as recognizable as emojis

### Solution 3: Terminal Detection (Not Recommended)

Detect the terminal and use empirical width tables:

```go
func emojiWidth(emoji rune) int {
    switch os.Getenv("TERM_PROGRAM") {
    case "iTerm.app":
        return iTermEmojiWidths[emoji]
    case "Apple_Terminal":
        return appleTerminalEmojiWidths[emoji]
    // ... etc
    }
    return 2 // default
}
```

**Pros:**
- Could work for specific known terminals

**Cons:**
- Maintenance nightmare
- Fragile (terminal versions change)
- Incomplete (can't cover all terminals)
- Environment detection is unreliable

### Solution 4: Accept Imperfect Alignment

Just live with the misalignment.

**Pros:**
- No code changes
- It still "works"

**Cons:**
- Looks unprofessional
- May confuse users

### Solution 5: Right-Align Variable Content

Instead of left-aligning with padding, right-align the variable-width content:

```
         👤 Commit Batch #1 [ACTIVE]
✨ Recommendation: 6 commits
```

Or use a different layout entirely that doesn't depend on character-level alignment.

**Pros:**
- Avoids the padding problem entirely

**Cons:**
- May not fit the desired UI design
- Complex to implement

---

## Recommendation

**Use Solution 1: Replace emojis with ASCII indicators.**

```go
// In BatchListItem.Label():
func (b BatchListItem) Label() string {
    var prefix string
    switch b.source {
    case AISource:
        prefix = "[R]" // Recommendation
    case UserSource:
        prefix = "[U]" // User-created
    case ForkedSource:
        prefix = "[F]" // Forked
    }
    return prefix + " " + b.label
}
```

This is the only solution that guarantees consistent alignment across all terminals, fonts, and platforms. Emojis in terminal UIs are fundamentally unreliable for width-sensitive layouts.

---

## References

- [Unicode Standard Annex #11: East Asian Width](https://www.unicode.org/reports/tr11/)
- [wcwidth and its problems](https://github.com/jquast/wcwidth)
- [Terminal emoji rendering issues](https://github.com/charmbracelet/lipgloss/issues)
- [The state of emoji on the command line](https://tonsky.me/blog/unicode/)

---

## Appendix: Debug Evidence

Debug logging showed:

```
Item 0: "👤 Commit Batch #1"
  - byteLen=22, runeLen=18, ansiWidth=18, labelWidth=28

Item 1: "✨ Recommendation: 6 commits"
  - byteLen=32, runeLen=28, ansiWidth=28, labelWidth=28

Line 0 ansiWidth: 46
Line 1 ansiWidth: 46
```

Both lines calculate to identical ansiWidth (46), yet render at different visual widths. This proves the mismatch between `ansi.StringWidth()` and terminal rendering.
