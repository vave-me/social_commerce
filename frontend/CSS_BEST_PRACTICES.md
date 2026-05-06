# 📚 CSS Best Practices & Style Guide

## 🎨 Premier League Design System

### Core Colors
```css
/* Primary Brand Colors */
--premier-purple: #37003c;  /* Main purple */
--premier-green: #00ff87;   /* Main green */
--premier-green-hover: #00cc6e;  /* Hover state */

/* Never use gradients - always solid colors */
✅ background: #00ff87;
❌ background: linear-gradient(135deg, #00ff87 0%, #00cc6e 100%);
```

### Color Usage Guidelines

#### Buttons
```css
/* Primary CTA Button */
.primaryButton {
  background: #00ff87;
  color: #37003c;
  font-weight: 700;
  border: none;
  transition: all 0.2s ease;
}

.primaryButton:hover {
  background: #00cc6e;
  transform: translateY(-1px);
}

/* Secondary Button */
.secondaryButton {
  background: transparent;
  color: #37003c;
  border: 1.5px solid #37003c;
}

.secondaryButton:hover {
  background: rgba(0, 255, 135, 0.1);
  border-color: #00ff87;
}
```

## ♿ Accessibility Standards

### Focus States (WCAG 2.1 Compliant)
```css
/* All interactive elements must have focus states */
.element:focus {
  outline: none;
  border-color: #00ff87;
  border-width: 2px;
  box-shadow: 0 0 0 3px rgba(0, 255, 135, 0.1);
}

/* Alternative for elements without borders */
.element:focus-visible {
  outline: 2px solid #00ff87;
  outline-offset: 2px;
}
```

### Touch Targets
```css
/* Minimum touch target size */
.button {
  min-height: 44px;  /* WCAG 2.1 requirement */
  min-width: 44px;   /* For icon-only buttons */
}
```

## 🌓 Dark Mode Support

```css
/* Always provide dark mode alternatives */
.component {
  background: #ffffff;
  color: #37003c;
}

@media (prefers-color-scheme: dark) {
  .component {
    background: var(--gray-900);
    color: #00ff87;
  }
}
```

## 📱 Responsive Design

### Breakpoints
```css
/* Mobile First Approach */
/* Default: Mobile styles */

/* Tablet */
@media (min-width: 768px) { }

/* Desktop */
@media (min-width: 1024px) { }

/* Large Desktop */
@media (min-width: 1440px) { }
```

### Container Widths
```css
.container {
  width: 100%;
  max-width: 1400px;
  margin: 0 auto;
  padding: 0 1rem;
}
```

## 🎯 Component Standards

### Card Components
```css
.card {
  background: var(--surface-primary);
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-lg);
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  transition: all 0.2s ease;
}

.card:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  border-color: #00ff87;
}
```

### Form Inputs
```css
.input {
  padding: 8px 12px;
  border: 1px solid var(--border-primary);
  border-radius: var(--radius-md);
  font-size: 14px;
  transition: all 0.2s ease;
}

.input:focus {
  outline: none;
  border-color: #00ff87;
  border-width: 2px;
  box-shadow: 0 0 0 3px rgba(0, 255, 135, 0.1);
}
```

### Scrollbars
```css
/* Custom scrollbar styling */
.container {
  scrollbar-width: thin;
  scrollbar-color: #00ff87 transparent;
}

.container::-webkit-scrollbar {
  width: 6px;
}

.container::-webkit-scrollbar-track {
  background: transparent;
}

.container::-webkit-scrollbar-thumb {
  background: #00ff87;
  border-radius: 3px;
}

.container::-webkit-scrollbar-thumb:hover {
  background: #00cc6e;
}
```

## 🚫 Common Mistakes to Avoid

### ❌ Don't Use:
1. **Gradients** - Keep design clean and minimal
2. **Heavy shadows** - Use subtle shadows only
3. **Hardcoded colors** - Always use CSS variables
4. **Inline styles** - Keep styles in CSS modules
5. **!important** - Fix specificity issues properly
6. **Generic class names** - Use descriptive, component-scoped names

### ✅ Do Use:
1. **CSS Variables** - For maintainable theming
2. **Solid colors** - Clean, professional look
3. **Consistent spacing** - Use spacing variables
4. **Semantic naming** - Clear, descriptive class names
5. **Mobile-first** - Start with mobile, enhance for desktop
6. **Focus states** - On all interactive elements

## 🔧 Performance Optimization

### CSS Best Practices
```css
/* Use CSS containment for better performance */
.card {
  contain: layout style paint;
}

/* Avoid expensive properties in animations */
/* Good - transforms are GPU accelerated */
.element {
  transform: translateY(-2px);
}

/* Bad - triggers layout recalculation */
.element {
  top: -2px;
}
```

### Critical CSS
- Keep above-the-fold CSS minimal
- Lazy load non-critical styles
- Use CSS modules for automatic code splitting

## 📏 Naming Conventions

### BEM-inspired Approach
```css
/* Block */
.card { }

/* Element */
.cardHeader { }
.cardBody { }
.cardFooter { }

/* Modifier */
.cardActive { }
.cardDisabled { }
```

### State Classes
```css
.isActive { }
.isDisabled { }
.isLoading { }
.hasError { }
```

## 🧪 Testing Checklist

Before committing CSS changes, verify:

- [ ] Focus states work with keyboard navigation
- [ ] Colors meet WCAG contrast requirements
- [ ] Touch targets are at least 44x44px
- [ ] Dark mode displays correctly
- [ ] Responsive design works on all breakpoints
- [ ] No console errors or warnings
- [ ] Animations respect prefers-reduced-motion
- [ ] Scrollbars use Premier League green
- [ ] No gradients used
- [ ] CSS variables used for colors

## 📖 Resources

- [WCAG 2.1 Guidelines](https://www.w3.org/WAI/WCAG21/quickref/)
- [CSS Variables Guide](https://developer.mozilla.org/en-US/docs/Web/CSS/Using_CSS_custom_properties)
- [Premier League Brand Guidelines](https://www.premierleague.com/)