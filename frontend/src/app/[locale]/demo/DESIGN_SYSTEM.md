# Ecosystem OS Demo - Design System

## Color Palette

### Primary Colors (Monochrome)
```css
--color-black: #0a0a0a;        /* Primary black */
--color-dark: #1a1a1a;         /* Dark gray */
--color-medium-dark: #2a2a2a;  /* Medium dark */
--color-gray: #4a4a4a;         /* Standard gray */
--color-medium: #6b6b6b;       /* Medium gray */
--color-light: #8a8a8a;        /* Light gray */
--color-lighter: #b0b0b0;      /* Lighter gray */
--color-subtle: #d0d0d0;       /* Subtle gray */
--color-border: #e5e5e7;       /* Border color */
--color-bg-light: #f0f0f0;     /* Light background */
--color-bg-lighter: #f5f5f5;   /* Lighter background */
--color-bg-white: #fafafa;     /* Off-white background */
--color-white: #ffffff;        /* Pure white */
```

### Forbidden Colors (DO NOT USE)
```css
/* NEVER USE THESE */
--forbidden-green: #00a86b;    /* Old green - REMOVED */
--forbidden-red: #ff4444;      /* Old red - REMOVED */
--forbidden-blue: #2196F3;     /* Old blue - REMOVED */
--forbidden-yellow: #FFC107;   /* Old yellow - REMOVED */
```

### Semantic Colors (Monochrome Variants)
```css
--color-success: #1a1a1a;      /* Dark for success */
--color-error: #0a0a0a;        /* Black for errors */
--color-warning: #4a4a4a;      /* Gray for warnings */
--color-info: #6b6b6b;         /* Medium gray for info */
```

## Typography

### Font Stack
```css
--font-primary: -apple-system, BlinkMacSystemFont, 'SF Pro Display', 'Segoe UI', Roboto, 'Helvetica Neue', sans-serif;
--font-mono: 'SF Mono', Monaco, 'Cascadia Code', 'Roboto Mono', monospace;
```

### Font Sizes
```css
--text-xs: 0.75rem;      /* 12px */
--text-sm: 0.875rem;     /* 14px */
--text-base: 1rem;       /* 16px */
--text-lg: 1.125rem;     /* 18px */
--text-xl: 1.25rem;      /* 20px */
--text-2xl: 1.5rem;      /* 24px */
--text-3xl: 1.875rem;    /* 30px */
--text-4xl: 2.25rem;     /* 36px */
--text-5xl: 3rem;        /* 48px */
--text-6xl: 3.75rem;     /* 60px */
--text-7xl: 4.5rem;      /* 72px */
```

### Font Weights
```css
--font-normal: 400;
--font-medium: 500;
--font-semibold: 600;
--font-bold: 700;
--font-extrabold: 800;
```

### Line Heights
```css
--leading-tight: 1.1;
--leading-snug: 1.2;
--leading-normal: 1.5;
--leading-relaxed: 1.6;
--leading-loose: 1.8;
```

## Spacing

### Base Scale
```css
--space-0: 0;
--space-1: 0.25rem;     /* 4px */
--space-2: 0.5rem;      /* 8px */
--space-3: 0.75rem;     /* 12px */
--space-4: 1rem;        /* 16px */
--space-5: 1.25rem;     /* 20px */
--space-6: 1.5rem;      /* 24px */
--space-8: 2rem;        /* 32px */
--space-10: 2.5rem;     /* 40px */
--space-12: 3rem;       /* 48px */
--space-16: 4rem;       /* 64px */
--space-20: 5rem;       /* 80px */
--space-24: 6rem;       /* 96px */
```

## Border Radius

```css
--radius-none: 0;
--radius-sm: 0.25rem;    /* 4px */
--radius-md: 0.5rem;     /* 8px */
--radius-lg: 0.75rem;    /* 12px */
--radius-xl: 1rem;       /* 16px */
--radius-2xl: 1.25rem;   /* 20px */
--radius-full: 9999px;   /* Pill shape */
```

## Shadows (Monochrome)

```css
--shadow-xs: 0 1px 2px rgba(10, 10, 10, 0.05);
--shadow-sm: 0 2px 4px rgba(10, 10, 10, 0.08);
--shadow-md: 0 4px 8px rgba(10, 10, 10, 0.1);
--shadow-lg: 0 8px 16px rgba(10, 10, 10, 0.12);
--shadow-xl: 0 12px 24px rgba(10, 10, 10, 0.15);
--shadow-2xl: 0 20px 40px rgba(10, 10, 10, 0.2);
--shadow-inner: inset 0 2px 4px rgba(10, 10, 10, 0.06);
```

## Components

### Buttons

#### Primary Button
```css
.primaryBtn {
  background: #0a0a0a;
  color: #ffffff;
  padding: 0.75rem 1.5rem;
  border-radius: 0.5rem;
  font-weight: 600;
  border: none;
  cursor: pointer;
  transition: all 0.3s ease;
}
.primaryBtn:hover {
  background: #1a1a1a;
  transform: translateY(-2px);
  box-shadow: 0 8px 16px rgba(10, 10, 10, 0.12);
}
```

#### Secondary Button
```css
.secondaryBtn {
  background: #ffffff;
  color: #0a0a0a;
  padding: 0.75rem 1.5rem;
  border-radius: 0.5rem;
  font-weight: 600;
  border: 2px solid #0a0a0a;
  cursor: pointer;
  transition: all 0.3s ease;
}
.secondaryBtn:hover {
  background: #0a0a0a;
  color: #ffffff;
}
```

#### Ghost Button
```css
.ghostBtn {
  background: transparent;
  color: #0a0a0a;
  padding: 0.75rem 1.5rem;
  border-radius: 0.5rem;
  font-weight: 600;
  border: 2px solid #e5e5e7;
  cursor: pointer;
  transition: all 0.3s ease;
}
.ghostBtn:hover {
  border-color: #0a0a0a;
  background: #fafafa;
}
```

### Cards

```css
.card {
  background: #ffffff;
  border: 1px solid #e5e5e7;
  border-radius: 1rem;
  padding: 1.5rem;
  transition: all 0.3s ease;
}
.card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 16px rgba(10, 10, 10, 0.08);
}
```

### Forms

#### Input Fields
```css
.input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #e5e5e7;
  border-radius: 0.5rem;
  font-size: 1rem;
  background: #ffffff;
  transition: all 0.3s ease;
}
.input:focus {
  outline: none;
  border-color: #0a0a0a;
  box-shadow: 0 0 0 3px rgba(10, 10, 10, 0.1);
}
```

#### Select Dropdowns
```css
.select {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #e5e5e7;
  border-radius: 0.5rem;
  font-size: 1rem;
  background: #ffffff;
  cursor: pointer;
}
```

### Navigation

```css
.nav {
  background: #ffffff;
  border-bottom: 1px solid #e5e5e7;
  padding: 1rem 0;
}
.navLink {
  color: #6b6b6b;
  font-weight: 500;
  transition: color 0.3s ease;
}
.navLink:hover {
  color: #0a0a0a;
}
.navLinkActive {
  color: #0a0a0a;
  font-weight: 700;
}
```

### Hero Sections

```css
.hero {
  background: linear-gradient(135deg, #0a0a0a 0%, #1a1a1a 100%);
  padding: 6rem 0;
  position: relative;
  overflow: hidden;
}
.heroTitle {
  font-size: 4rem;
  font-weight: 700;
  background: linear-gradient(135deg, #ffffff 0%, #e0e0e0 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  line-height: 1.1;
}
.heroSubtitle {
  color: #b0b0b0;
  font-size: 1.5rem;
  line-height: 1.6;
}
```

### Badges

```css
.badge {
  display: inline-block;
  padding: 0.25rem 0.75rem;
  background: #f0f0f0;
  color: #4a4a4a;
  border-radius: 9999px;
  font-size: 0.875rem;
  font-weight: 600;
}
.badgeDark {
  background: #0a0a0a;
  color: #ffffff;
}
```

## Animations

### Transitions
```css
--transition-fast: 150ms ease;
--transition-base: 300ms ease;
--transition-slow: 500ms ease;
```

### Hover Effects
```css
/* Lift Effect */
.lift:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 16px rgba(10, 10, 10, 0.12);
}

/* Scale Effect */
.scale:hover {
  transform: scale(1.02);
}

/* Glow Effect (Monochrome) */
.glow:hover {
  box-shadow: 0 0 20px rgba(10, 10, 10, 0.2);
}
```

## Layout

### Container Widths
```css
--container-xs: 20rem;     /* 320px */
--container-sm: 24rem;     /* 384px */
--container-md: 28rem;     /* 448px */
--container-lg: 32rem;     /* 512px */
--container-xl: 36rem;     /* 576px */
--container-2xl: 42rem;    /* 672px */
--container-3xl: 48rem;    /* 768px */
--container-4xl: 56rem;    /* 896px */
--container-5xl: 64rem;    /* 1024px */
--container-6xl: 72rem;    /* 1152px */
--container-7xl: 80rem;    /* 1280px */
--container-full: 100%;
```

### Breakpoints
```css
--screen-sm: 640px;
--screen-md: 768px;
--screen-lg: 1024px;
--screen-xl: 1280px;
--screen-2xl: 1536px;
```

## Usage Guidelines

### DO's ✅
- Use monochrome palette exclusively
- Maintain high contrast for readability
- Use subtle shadows for depth
- Apply consistent spacing
- Follow the type scale
- Use semantic HTML
- Ensure accessibility (WCAG 2.1 AA)

### DON'Ts ❌
- Never use bright colors (green, red, blue, yellow)
- Avoid gradient text on small sizes
- Don't mix border radius styles
- Never use inline styles for colors
- Avoid custom shadows outside the system
- Don't create new color variations

## Implementation Examples

### Page Header
```jsx
<header style={{
  background: '#ffffff',
  borderBottom: '1px solid #e5e5e7',
  padding: '1rem 0'
}}>
  <nav style={{
    maxWidth: '1280px',
    margin: '0 auto',
    padding: '0 2rem',
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between'
  }}>
    <div style={{color: '#0a0a0a', fontWeight: 700, fontSize: '1.25rem'}}>
      Ecosystem OS
    </div>
    <button style={{
      background: '#0a0a0a',
      color: '#ffffff',
      padding: '0.75rem 1.5rem',
      borderRadius: '0.5rem',
      border: 'none',
      fontWeight: 600,
      cursor: 'pointer'
    }}>
      Get Started
    </button>
  </nav>
</header>
```

### Feature Card
```jsx
<div style={{
  background: '#ffffff',
  border: '1px solid #e5e5e7',
  borderRadius: '1rem',
  padding: '2rem',
  transition: 'all 0.3s ease'
}}>
  <h3 style={{
    fontSize: '1.5rem',
    fontWeight: 700,
    color: '#0a0a0a',
    marginBottom: '0.5rem'
  }}>
    Feature Title
  </h3>
  <p style={{
    color: '#6b6b6b',
    lineHeight: 1.6
  }}>
    Feature description text
  </p>
</div>
```

## Accessibility

### Color Contrast Ratios
- Large text (18pt+): 3:1 minimum
- Normal text: 4.5:1 minimum
- UI components: 3:1 minimum

### Focus States
```css
:focus-visible {
  outline: 2px solid #0a0a0a;
  outline-offset: 2px;
}
```

### Screen Reader Support
- Use semantic HTML
- Provide alt text for images
- Use ARIA labels where needed
- Ensure keyboard navigation

---

*Last Updated: 2024*
*Version: 1.0*