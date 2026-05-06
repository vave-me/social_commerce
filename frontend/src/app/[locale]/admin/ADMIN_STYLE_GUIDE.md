# Admin Interface Style Guide

## Overview
This document outlines the standardized styling system for the admin interface. All admin components follow these consistent patterns for a professional, elegant, and accessible user experience.

## CSS Architecture

### Design Principles
- **Standalone Components**: Each component has its own CSS module with complete styles
- **No Shared Modules**: No `composes` or shared CSS modules - only global CSS variables
- **Consistent Variables**: All components use `--admin-*` prefixed CSS variables
- **WCAG 2.1 Compliant**: Full accessibility support with focus states and high contrast modes

### File Structure
```
admin/
├── admin-button-standards.css    # Button style reference
├── admin-table-standards.css     # Table style reference  
├── admin-form-standards.css      # Form style reference
└── [component]/
    ├── [Component].client.jsx    # Client component
    └── [Component].module.css    # Standalone CSS module
```

## Standard Components

### 1. Buttons (`admin-button-standards.css`)

#### Button Types
- `.primaryButton` - Main CTAs (blue background)
- `.secondaryButton` - Secondary actions (white/transparent)
- `.actionButton` - Small table/list actions
- `.iconButton` - Icon-only buttons
- `.deleteButton` - Destructive actions (red)
- `.saveButton` - Save actions (green)
- `.cancelButton` - Cancel/close actions
- `.backButton` - Navigation back
- `.editButton` - Edit actions
- `.submitButton` - Form submissions
- `.refreshButton` - Refresh/reload
- `.exportButton` - Export functionality

#### Standard Properties
- Height: `2.5rem` (normal), `2rem` (compact)
- Font size: `var(--admin-font-sm)`
- Border radius: `var(--admin-radius-md)`
- Transition: `all var(--admin-transition-fast)`
- Hover effect: `translateY(-1px)` + shadow
- Focus: `2px solid outline` with offset

### 2. Tables (`admin-table-standards.css`)

#### Table Structure
```css
.tableContainer
  └── .tableHeader
      └── .tableTitle + .tableActions
  └── .table
      └── .tableHeaderRow (grid layout)
      └── .tableBody
          └── .tableRow (grid layout)
              └── .tableCell
```

#### Key Features
- Grid-based layout for responsive control
- Consistent hover states on rows
- Status badges (`.statusActive`, `.statusPending`, etc.)
- Loading states with shimmer animation
- Empty states with icons
- Built-in pagination controls
- Sortable headers with indicators
- Mobile-responsive card transformation

### 3. Forms (`admin-form-standards.css`)

#### Form Elements
- `.formGroup` - Field wrapper
- `.formLabel` - Field labels with required indicator
- `.input` / `.formInput` - Text inputs
- `.select` / `.formSelect` - Dropdowns
- `.textarea` / `.formTextarea` - Multi-line text
- `.checkbox` - Checkboxes with custom styling
- `.radio` - Radio buttons
- `.switch` - Toggle switches

#### Validation States
- `.inputError` - Red border with error shadow
- `.inputSuccess` - Green border with success shadow
- `.errorMessage` - Red error text below field
- `.successMessage` - Green success text
- `.helpText` - Gray helper text

## CSS Variables

### Colors
```css
--admin-primary: #1e40af;           /* Primary blue */
--admin-success: #059669;           /* Success green */
--admin-warning: #d97706;           /* Warning orange */
--admin-danger: #dc2626;            /* Danger red */
--admin-info: #0891b2;              /* Info cyan */
```

### Backgrounds
```css
--admin-bg-primary: #ffffff;        /* Main background */
--admin-bg-secondary: #f9fafb;      /* Section background */
--admin-bg-tertiary: #f3f4f6;       /* Hover states */
```

### Text
```css
--admin-text-primary: #111827;      /* Main text */
--admin-text-secondary: #6b7280;    /* Secondary text */
--admin-text-tertiary: #9ca3af;     /* Muted text */
--admin-text-inverse: #ffffff;      /* Inverse text */
```

### Typography Scale
```css
--admin-font-xs: 0.75rem;           /* 12px */
--admin-font-sm: 0.875rem;          /* 14px */
--admin-font-base: 1rem;            /* 16px */
--admin-font-lg: 1.125rem;          /* 18px */
--admin-font-xl: 1.25rem;           /* 20px */
--admin-font-2xl: 1.5rem;           /* 24px */
--admin-font-3xl: 1.875rem;         /* 30px */
```

### Spacing
```css
--admin-spacing-xs: 0.25rem;        /* 4px */
--admin-spacing-sm: 0.5rem;         /* 8px */
--admin-spacing-md: 1rem;           /* 16px */
--admin-spacing-lg: 1.5rem;         /* 24px */
--admin-spacing-xl: 2rem;           /* 32px */
--admin-spacing-2xl: 3rem;          /* 48px */
```

## Responsive Design

### Breakpoints
- Desktop: > 1024px (full layout)
- Tablet: 768px - 1024px (condensed layout)
- Mobile: < 768px (stacked layout)
- Small Mobile: < 480px (single column)

### Mobile Patterns
- Tables transform to cards
- Navigation collapses to hamburger
- Forms stack vertically
- Button groups become full-width

## Accessibility

### Focus Management
- All interactive elements have visible focus states
- Focus outline: `2px solid var(--admin-primary)`
- Focus offset: `2px` for better visibility

### High Contrast Support
```css
@media (prefers-contrast: high) {
  /* Increased border widths */
  /* Enhanced focus outlines */
  /* Stronger color contrasts */
}
```

### Reduced Motion
```css
@media (prefers-reduced-motion: reduce) {
  /* Disabled animations */
  /* Instant transitions */
  /* No transform effects */
}
```

## Dark Mode

All components support dark mode through CSS variables that automatically switch:

```css
@media (prefers-color-scheme: dark) {
  --admin-bg-primary: #1f2937;
  --admin-bg-secondary: #111827;
  --admin-text-primary: #f9fafb;
  /* ... other dark mode overrides */
}
```

## Implementation Guide

### Creating a New Admin Component

1. **Create Component Structure**:
```jsx
// ComponentName.client.jsx
import styles from './ComponentName.module.css';
```

2. **Copy Standard Styles**:
- Copy relevant sections from standard files
- Customize grid layouts and specific needs
- Maintain consistent variable usage

3. **Follow Naming Conventions**:
- Container: `.container`, `.content`
- Headers: `.header`, `.title`, `.subtitle`
- Actions: `.primaryButton`, `.actionButton`
- States: `.loading`, `.error`, `.empty`

4. **Test Responsiveness**:
- Check all breakpoints
- Verify touch targets (min 44x44px)
- Test keyboard navigation

## Component Status

### ✅ Fully Standardized
- AdminDashboard
- MerchantSettings
- MerchantAnalytics
- OrdersManagement

### 🔄 Partial Standardization
- UserManagement
- ProductManagement
- Other existing components

### Standard Files Created
1. `admin-button-standards.css` - Complete button system
2. `admin-table-standards.css` - Table patterns
3. `admin-form-standards.css` - Form elements
4. `ADMIN_STYLE_GUIDE.md` - This documentation

## Maintenance

### Adding New Styles
1. Update the relevant standard file
2. Document in this guide
3. Apply to affected components
4. Test across all breakpoints

### Updating Variables
1. Modify in `global.css`
2. Check dark mode overrides
3. Test high contrast mode
4. Verify across all components

---

*Last Updated: January 2025*
*Version: 1.0.0*