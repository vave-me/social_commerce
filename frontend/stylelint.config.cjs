module.exports = {
  extends: [
    "stylelint-config-standard",
    "stylelint-config-recommended",
  ],
  plugins: [],
  rules: {
    /* Disallow transition: all for performance */
    "declaration-property-value-disallowed-list": {
      "transition": [/\ball\b/i]
    },
    
    /* Enforce CSS custom properties for common values */
    "declaration-property-value-allowed-list": {
      "font-size": [/var\(--text-/, /var\(--font-/, /inherit/, /\d+px/],
      "font-weight": [/var\(--font-/, /\d{3}/, /inherit/],
      "color": [/var\(--color-/, /#[0-9a-fA-F]{3,6}/, /inherit/, /currentColor/, /transparent/],
      "background-color": [/var\(--color-/, /#[0-9a-fA-F]{3,6}/, /transparent/, /inherit/],
      "padding": [/var\(--space-/, /0/, /inherit/],
      "margin": [/var\(--space-/, /0/, /auto/, /inherit/],
      "gap": [/var\(--space-/, /\d+px/, /inherit/],
      "border-radius": [/var\(--radius-/, /0/, /50%/, /inherit/],
      "box-shadow": [/var\(--shadow-/, /none/, /inherit/]
    },
    
    /* Disallow excessive z-index values */
    "declaration-property-value-disallowed-list": {
      "z-index": [/\d{4,}/], /* No z-index > 999 */
      "transition": [/\ball\b/i]
    },
    
    /* Enforce consistent order */
    "order/properties-alphabetical-order": null,
    "declaration-block-no-redundant-longhand-properties": true,
    
    /* Disallow !important except in utility classes */
    "declaration-no-important": [
      true,
      {
        "severity": "warning"
      }
    ],
    
    /* Enforce naming patterns */
    "selector-class-pattern": [
      "^[a-z][a-zA-Z0-9]+$",
      {
        "message": "Use camelCase for class names"
      }
    ],
    
    /* Limit nesting depth */
    "max-nesting-depth": [
      3,
      {
        "ignore": ["blockless-at-rules", "pseudo-classes"]
      }
    ],
    
    /* Disallow duplicate selectors */
    "no-duplicate-selectors": true,
    
    /* Prefer CSS modules composition */
    "property-no-unknown": [
      true,
      {
        "ignoreProperties": ["composes"]
      }
    ]
  }
}; 