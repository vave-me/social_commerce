# CSS Architecture Documentation

## Overview
This document outlines the CSS architecture for the frontend application, ensuring consistency, maintainability, and elimination of duplications.

## CSS Variable System

### Color Palette
All colors are defined in `global.css` and should be used consistently:

```css
/* Brand Colors */
--premier-purple: #37003c;
--premier-purple-hover: #4a0052;
--premier-purple-pale: rgba(55, 0, 60, 0.08);
--premier-green: #00ff87;
--premier-green-hover: #00cc73;
--premier-green-pale: rgba(0, 255, 135, 0.08);

/* Text Colors */
--text-primary: var(--color-neutral-900);
--text-secondary: var(--color-neutral-500);
--text-tertiary: var(--color-neutral-400);

/* Background Colors */
--bg-primary: #ffffff;
--bg-secondary: #fafafa;
--bg-tertiary: #f5f5f5;
--bg-elevated: #ffffff;
--bg-overlay: rgba(0, 0, 0, 0.5);
```

### Z-Index Scale
Standardized z-index values to prevent conflicts:

```css
--z-base: 0;
--z-dropdown: 100;
--z-sticky: 200;
--z-overlay: 300;
--z-modal: 400;
--z-popover: 500;
--z-tooltip: 600;
--z-toast: 700;
--z-max: 9999;
```

**Usage Guidelines:**
- Header: `var(--z-sticky)`
- Dropdowns: `var(--z-dropdown)`
- Mobile Nav: `var(--z-overlay)`
- Modals: `var(--z-modal)`
- Floating buttons: `var(--z-sticky)`

### Spacing System
Based on 4px unit for consistent rhythm:

```css
--space-0: 0;
--space-1: 4px;
--space-2: 8px;
--space-3: 12px;
--space-4: 16px;
--space-5: 20px;
--space-6: 24px;
--space-8: 32px;
--space-10: 40px;
--space-12: 48px;
--space-16: 64px;
```

### Shadow System
Consistent shadow definitions:

```css
--shadow-xs: 0 1px 2px rgba(0, 0, 0, 0.05);
--shadow-sm: 0 1px 3px rgba(0, 0, 0, 0.1);
--shadow-md: 0 4px 6px rgba(0, 0, 0, 0.07);
--shadow-lg: 0 10px 15px rgba(0, 0, 0, 0.1);
--shadow-xl: 0 20px 25px rgba(0, 0, 0, 0.1);
```

## Component Styles

### Button Component
Single consolidated button style definition:

```css
.btn {
  /* Base styles in global.css */
  padding: var(--space-2) var(--space-4);
  border-radius: var(--radius-lg);
  transition: var(--transition-base);
  min-height: 40px;
}

.btn-primary {
  background: var(--premier-purple);
  color: var(--white);
}
```

### Card Component
Single consolidated card definition:

```css
.card {
  background: var(--bg-elevated);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-lg);
  padding: var(--space-4);
  box-shadow: var(--shadow-sm);
  transition: all var(--transition-base);
}
```

### Focus States
Unified focus state handling:

```css
:focus-visible {
  outline: 2px solid var(--premier-purple);
  outline-offset: 2px;
}

/* Dark mode */
@media (prefers-color-scheme: dark) {
  :focus-visible {
    outline-color: var(--premier-green);
  }
}
```

## Header Components Architecture

### Component Hierarchy
```
Header.module.css (z-index: var(--z-sticky))
├── Logo.module.css
├── SearchBar.module.css
├── DesktopNav.module.css
│   └── NavItem.module.css
├── UserMenu.module.css (dropdown: var(--z-dropdown))
├── MobileNavMenu.module.css (overlay: var(--z-overlay))
└── BottomNav.module.css (z-index: calc(var(--z-sticky) - 10))
```

### Style Guidelines for Header Components

1. **Never redefine global CSS variables** - Use existing variables from global.css
2. **Use semantic color variables** - Don't hardcode hex values
3. **Follow z-index scale** - Use CSS variables for z-index
4. **Consistent spacing** - Use spacing variables (--space-*)
5. **Transitions** - Use standardized transitions (--transition-base, etc.)

## Best Practices

### DO's
- ✅ Use CSS variables for all colors, spacing, and z-index values
- ✅ Reference global.css variables in component styles
- ✅ Use semantic naming for component-specific classes
- ✅ Apply WCAG 2.1 compliance (min 44px touch targets on mobile)
- ✅ Use calc() for relative values when needed

### DON'Ts
- ❌ Don't hardcode colors (use variables)
- ❌ Don't redefine CSS variables in component files
- ❌ Don't use arbitrary z-index values
- ❌ Don't duplicate button/card/common component styles
- ❌ Don't override global focus styles without good reason

## Animation & Transitions

### Global Animations
Defined in global.css and available everywhere:
- `fadeIn`
- `fadeOut`
- `slideUp`
- `slideDown`
- `pulse`
- `spin`

### Transition Durations
```css
--transition-fast: 150ms cubic-bezier(0.4, 0, 0.2, 1);
--transition-base: 200ms cubic-bezier(0.4, 0, 0.2, 1);
--transition-slow: 300ms cubic-bezier(0.4, 0, 0.2, 1);
```

## Dark Mode Support

All components should support dark mode using:
1. CSS variables that automatically adapt
2. `@media (prefers-color-scheme: dark)` for specific overrides
3. Premier green accent for dark mode interactions

## Accessibility

### WCAG 2.1 Compliance
- Minimum touch targets: 44x44px on mobile
- Focus indicators: 2px outline with proper contrast
- Reduced motion: Respect `prefers-reduced-motion`
- High contrast: Support `prefers-contrast`

### Focus Management
```css
/* Universal focus style */
:focus-visible {
  outline: 2px solid var(--premier-purple);
  outline-offset: 2px;
}
```

## File Organization

```
src/
├── app/
│   └── global.css          # Global styles, variables, utilities
├── components/
│   ├── Header/
│   │   └── *.module.css    # Component-specific styles
│   └── [Component]/
│       └── *.module.css
└── styles/
    └── design-system.css    # Additional design tokens (if needed)
```

## Validation Checklist

Before committing CSS changes:
- [ ] No hardcoded colors - use CSS variables
- [ ] No duplicate style definitions
- [ ] Z-index uses global scale variables
- [ ] Focus states are accessible
- [ ] Dark mode is supported
- [ ] Mobile responsiveness is maintained
- [ ] No overshadowing of global styles
- [ ] WCAG 2.1 compliance checked

## Migration Guide

When updating existing components:
1. Replace hardcoded colors with CSS variables
2. Update z-index to use global scale
3. Remove duplicate style definitions
4. Ensure focus states use global styles
5. Test in both light and dark modes
6. Verify mobile responsiveness

## Performance Considerations

- Use CSS variables for dynamic theming (no JS required)
- Minimize use of `calc()` in frequently animated properties
- Prefer `transform` and `opacity` for animations
- Use `will-change` sparingly and remove after animation

---

Last Updated: 2025-08-11
Version: 1.0.0