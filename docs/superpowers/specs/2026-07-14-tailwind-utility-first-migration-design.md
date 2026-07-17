# Tailwind Utility-First Migration Design

## Goal

Move frontend visual implementation from semantic classes backed by hand-written CSS to TailwindCSS utilities while preserving the current v10 visual result.

## Rules

- Keep `tokens.css` and `themes.css` as the Light/Dark semantic token source.
- Keep only global normalization, body rendering, reduced-motion rules, scrollbar styling, complex pseudo-elements, and keyframes in CSS.
- Express component layout, spacing, typography, borders, colors, responsive behavior, and ordinary states with Tailwind utilities in Vue templates.
- Do not replace design tokens with hard-coded theme-specific colors.
- Replace character and CSS-drawn interface icons with `lucide-vue-next`.
- Keep product marks and Harness abbreviations such as `SK`, `ML`, `Cx`, and `Cl`.
- Preserve DOM semantics, component contracts, labels, routes, Mock data, and interactions.

## Verification

- Capture visual baselines before migration.
- Compare Assets, Marketplace, Overview, Settings, Dialog, mobile drawer, Light, and Dark states after migration.
- Require Unit Test, E2E, Typecheck, ESLint, Build, Axe, overflow, and Console checks to pass.
- Business code must continue using shared UI/App components rather than native controls.

## Result

- `styles/index.css`: 508 lines to 75 lines.
- Scoped SFC styles: 18 blocks to 1 documented scrollbar exception.
- Interface glyphs and CSS-drawn arrows: replaced by `lucide-vue-next`.
- Visual regression: 9 baselines passed across core pages, dialogs, themes, and mobile drawer.
- Unit Test, E2E, Typecheck, ESLint, Build, Axe, Console, and overflow checks: passed.
