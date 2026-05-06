# CSS Duplication Refactoring Strategy

## Safety First Approach

### Phase 1: Container Classes (LOWEST RISK)

#### Pattern Found:
```css
.container {
    max-width: 1400px;
    margin: 0 auto;
    padding: [varies: 24px, 16px, 1rem, 2rem];
}
```

#### Refactoring Approach:
1. **DO NOT DELETE** original styles immediately
2. **ADD** base import and compose pattern
3. **TEST** thoroughly
4. **THEN REMOVE** duplicates

#### Safe Migration Pattern:
```css
/* OLD - Keep temporarily */
.container {
    max-width: 1400px;
    margin: 0 auto;
    padding: 24px;
}

/* NEW - Add alongside */
@import '../../styles/base-components.css';

.container {
    composes: base-container from '../../styles/base-components.css';
    padding: 24px; /* Override if different from base */
}

/* After testing, remove old definition */
```

### Phase 2: Button Classes

#### Common Patterns:
```css
.button {
    padding: [10px 20px, 12px 24px, etc];
    background: [#37003c, #00ff87, var(--primary)];
    border-radius: [8px, 25px, 9999px];
    min-height: [44px, 48px];
}
```

#### Migration:
1. Identify variant (primary/secondary/ghost)
2. Use base-button + variant class
3. Keep specific overrides minimal

### Phase 3: Card Classes

#### Patterns:
- Pattern A: Premier League cards (2px border)
- Pattern B: AI cards (1px border)
- Pattern C: Legacy cards (hardcoded colors)

### Files Priority Order:

#### HIGH IMPACT (Most Views):
1. `/app/[locale]/page.module.css` - Homepage
2. `/app/[locale]/games/page.module.css` - Games listing
3. `/app/[locale]/streams/page.module.css` - Streams listing
4. `/components/Header/Header.module.css` - Global header

#### MEDIUM IMPACT:
5. `/components/classified/ClassifiedCard.module.css`
6. `/components/streams/StreamCard.module.css` 
7. `/components/matches/MatchCard.module.css`
8. `/components/PostCard/PostCard.module.css`

#### LOW IMPACT:
- Admin pages
- Settings pages
- Profile pages

## Refactoring Rules:

### ✅ DO:
1. Keep functionality identical
2. Preserve responsive behavior
3. Maintain accessibility features
4. Document any deviations
5. Test each component after change

### ❌ DON'T:
1. Delete styles before testing
2. Change multiple components at once
3. Modify behavior, only structure
4. Ignore edge cases
5. Skip mobile testing

## Testing Checklist:
- [ ] Desktop view matches original
- [ ] Mobile view matches original
- [ ] Hover states work
- [ ] Focus states work
- [ ] Dark mode (if applicable)
- [ ] RTL support (if applicable)

## Rollback Plan:
1. Git commit before each component
2. Keep original styles commented
3. A/B test if possible
4. Monitor for visual regressions