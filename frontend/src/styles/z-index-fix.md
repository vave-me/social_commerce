# Z-Index Issues Found and Fixes Required

## Critical Issues:

1. **Conflicting Values:**
   - Comments: `z-index: 1000` (should use `--z-dropdown`)
   - CommentsFull: `z-index: 999999` (should use `--z-max`)
   - MessageForm: `z-index: 9999` (should use `--z-max`)
   - ProductModal: `z-index: 1000` (should use `--z-modal`)
   - VideoModal: `z-index: 9999` (should use `--z-max`)

2. **Files to Update:**
   - `/src/features/Comments/Comments.module.css:326` - Change to `var(--z-dropdown)`
   - `/src/features/CommentsFull/CommentsFull.module.css:8,29` - Change to `var(--z-max)`
   - `/src/features/Messages/MessageForm.module.css:8` - Change to `var(--z-max)`
   - `/src/features/CreateProductModal/ProductModal.module.css:15` - Change to `var(--z-modal)`
   - `/src/features/CreateVideoModal/VideoModal.module.css:26` - Change to `var(--z-max)`

## Standard Z-Index Scale (from global.css):
```css
--z-base: 0;          /* Base layer */
--z-raised: 1;        /* Slightly raised elements */
--z-dropdown: 1000;   /* Dropdowns and popovers */
--z-sticky: 1020;     /* Sticky headers */
--z-fixed: 1030;      /* Fixed position elements */
--z-modal-backdrop: 1040; /* Modal overlays */
--z-modal: 1050;      /* Modal dialogs */
--z-popover: 1060;    /* Popovers on top of modals */
--z-tooltip: 1070;    /* Tooltips */
--z-toast: 1080;      /* Toast notifications */
--z-max: 9999;        /* Maximum z-index */
```

## Usage Guidelines:
- Always use CSS custom properties instead of hardcoded values
- Components should use the appropriate semantic value
- Never use values above 9999
- Modal backdrops should always be below their modals
- Tooltips should always be on top