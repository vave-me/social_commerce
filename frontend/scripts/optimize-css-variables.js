#!/usr/bin/env node

const fs = require('fs').promises;
const path = require('path');
const glob = require('glob');
const postcss = require('postcss');

// Configuration
const CONFIG = {
  sourceDir: 'src',
  outputDir: 'src', // In-place modification
  backup: true,
  backupDir: 'css-backup',
  dryRun: false,
  verbose: false
};

// Variable naming conventions
const NAMING_CONVENTIONS = {
  // Color variables
  colors: {
    pattern: /^--(color-|clr-|c-)/,
    convention: '--color-{context}-{shade}',
    examples: ['--color-primary-500', '--color-text-muted', '--color-bg-surface']
  },
  // Spacing variables
  spacing: {
    pattern: /^--(space-|spacing-|sp-|p-|m-)/,
    convention: '--space-{size}',
    examples: ['--space-xs', '--space-md', '--space-2xl']
  },
  // Typography variables
  typography: {
    pattern: /^--(font-|text-|type-|fs-|fw-|lh-)/,
    convention: '--text-{property}-{value}',
    examples: ['--text-size-lg', '--text-weight-bold', '--text-line-height-tight']
  },
  // Layout variables
  layout: {
    pattern: /^--(width-|height-|size-|container-|grid-|flex-)/,
    convention: '--layout-{element}-{property}',
    examples: ['--layout-container-max', '--layout-sidebar-width', '--layout-grid-gap']
  },
  // Animation variables
  animation: {
    pattern: /^--(duration-|delay-|ease-|transition-|anim-)/,
    convention: '--anim-{property}-{value}',
    examples: ['--anim-duration-fast', '--anim-ease-out', '--anim-delay-short']
  },
  // Shadow variables
  shadows: {
    pattern: /^--(shadow-|elevation-|sh-)/,
    convention: '--shadow-{size}',
    examples: ['--shadow-sm', '--shadow-md', '--shadow-xl']
  },
  // Radius variables
  radius: {
    pattern: /^--(radius-|rounded-|br-)/,
    convention: '--radius-{size}',
    examples: ['--radius-sm', '--radius-md', '--radius-full']
  },
  // Z-index variables
  zIndex: {
    pattern: /^--(z-|zindex-|layer-)/,
    convention: '--z-{context}',
    examples: ['--z-modal', '--z-dropdown', '--z-tooltip']
  }
};

// Statistics
const stats = {
  filesProcessed: 0,
  variablesFound: 0,
  variablesOptimized: 0,
  inconsistencies: [],
  replacements: {}
};

/**
 * Get all CSS files
 */
async function getCSSFiles() {
  return new Promise((resolve, reject) => {
    glob(`${CONFIG.sourceDir}/**/*.css`, (err, files) => {
      if (err) reject(err);
      else resolve(files);
    });
  });
}

/**
 * Extract all CSS variables from content
 */
function extractVariables(content) {
  const variables = new Map();
  const varPattern = /--[\w-]+/g;
  const matches = content.match(varPattern) || [];
  
  matches.forEach(varName => {
    if (!variables.has(varName)) {
      variables.set(varName, {
        name: varName,
        occurrences: 0,
        definitions: [],
        usages: []
      });
    }
    variables.get(varName).occurrences++;
  });

  // Find definitions
  const definitionPattern = /(--[\w-]+)\s*:\s*([^;]+);/g;
  let match;
  while ((match = definitionPattern.exec(content)) !== null) {
    if (variables.has(match[1])) {
      variables.get(match[1]).definitions.push({
        value: match[2].trim(),
        line: content.substring(0, match.index).split('\n').length
      });
    }
  }

  // Find usages
  const usagePattern = /var\((--[\w-]+)(?:,\s*([^)]+))?\)/g;
  while ((match = usagePattern.exec(content)) !== null) {
    if (variables.has(match[1])) {
      variables.get(match[1]).usages.push({
        fallback: match[2] || null,
        line: content.substring(0, match.index).split('\n').length
      });
    }
  }

  return variables;
}

/**
 * Analyze variable naming consistency
 */
function analyzeNaming(variables) {
  const analysis = {
    wellNamed: [],
    poorlyNamed: [],
    suggestions: new Map()
  };

  variables.forEach((info, varName) => {
    let isWellNamed = false;
    let category = null;
    
    // Check against naming conventions
    for (const [cat, convention] of Object.entries(NAMING_CONVENTIONS)) {
      if (convention.pattern.test(varName)) {
        category = cat;
        // Check if it follows the specific convention
        isWellNamed = checkConvention(varName, convention);
        break;
      }
    }

    if (isWellNamed) {
      analysis.wellNamed.push(varName);
    } else {
      analysis.poorlyNamed.push(varName);
      // Generate suggestion
      const suggestion = generateSuggestion(varName, category, info);
      if (suggestion && suggestion !== varName) {
        analysis.suggestions.set(varName, suggestion);
      }
    }
  });

  return analysis;
}

/**
 * Check if variable follows convention
 */
function checkConvention(varName, convention) {
  // Basic check - can be enhanced with more specific rules
  const parts = varName.split('-').filter(p => p);
  
  // Should have at least 3 parts: --, category, descriptor
  if (parts.length < 2) return false;
  
  // Check for common anti-patterns
  const antiPatterns = [
    /\d{1}$/, // Single digit at end (use words like 'sm', 'md', 'lg')
    /[A-Z]/, // Capital letters (use kebab-case)
    /_/, // Underscores (use hyphens)
    /^--[a-z]$/, // Single letter variables
    /--var-/, // Redundant 'var' in name
    /--css-/ // Redundant 'css' in name
  ];

  return !antiPatterns.some(pattern => pattern.test(varName));
}

/**
 * Generate improved variable name suggestion
 */
function generateSuggestion(varName, category, info) {
  // Remove the -- prefix for processing
  let name = varName.substring(2);
  
  // Analyze the variable's value to understand its purpose
  const value = info.definitions[0]?.value || '';
  
  // Color variables
  if (category === 'colors' || value.match(/#[0-9a-f]{3,6}|rgb|hsl/i)) {
    if (name.includes('primary')) return '--color-primary-500';
    if (name.includes('secondary')) return '--color-secondary-500';
    if (name.includes('success')) return '--color-success-500';
    if (name.includes('error') || name.includes('danger')) return '--color-error-500';
    if (name.includes('warning')) return '--color-warning-500';
    if (name.includes('info')) return '--color-info-500';
    if (name.includes('text')) return `--color-text-${getModifier(name)}`;
    if (name.includes('bg') || name.includes('background')) return `--color-bg-${getModifier(name)}`;
    if (name.includes('border')) return `--color-border-${getModifier(name)}`;
    
    // Try to extract shade
    const shadeMatch = name.match(/(\d{2,3})/);
    if (shadeMatch) {
      const base = name.replace(/[-_]?\d{2,3}/, '').replace(/[-_]+/g, '-');
      return `--color-${base}-${shadeMatch[1]}`;
    }
  }
  
  // Spacing variables
  if (category === 'spacing' || value.match(/^\d+(\.\d+)?(px|rem|em|%)$/)) {
    const sizeMap = {
      '0': 'none',
      '1': 'xs',
      '2': 'sm',
      '4': 'md',
      '6': 'lg',
      '8': 'xl',
      '12': '2xl',
      '16': '3xl',
      '24': '4xl',
      '32': '5xl',
      '48': '6xl'
    };
    
    const numMatch = name.match(/\d+/);
    if (numMatch && sizeMap[numMatch[0]]) {
      return `--space-${sizeMap[numMatch[0]]}`;
    }
    
    if (name.includes('small') || name.includes('sm')) return '--space-sm';
    if (name.includes('medium') || name.includes('md')) return '--space-md';
    if (name.includes('large') || name.includes('lg')) return '--space-lg';
  }
  
  // Typography variables
  if (category === 'typography' || value.match(/^\d+(\.\d+)?(px|rem|em)$/) || value.match(/^(normal|bold|light)/)) {
    if (name.includes('size')) return `--text-size-${getSize(name, value)}`;
    if (name.includes('weight')) return `--text-weight-${getWeight(value)}`;
    if (name.includes('line') || name.includes('leading')) return `--text-line-height-${getModifier(name)}`;
    if (name.includes('family')) return `--text-family-${getModifier(name)}`;
  }
  
  // Animation variables
  if (category === 'animation' || value.match(/^\d+(\.\d+)?(s|ms)$/) || value.includes('ease') || value.includes('cubic-bezier')) {
    if (name.includes('duration')) return `--anim-duration-${getSpeed(value)}`;
    if (name.includes('delay')) return `--anim-delay-${getSpeed(value)}`;
    if (name.includes('ease')) return `--anim-ease-${getEasing(value)}`;
  }
  
  // Shadow variables
  if (value.includes('box-shadow') || value.match(/\d+px.*rgba/)) {
    return `--shadow-${getSize(name, value)}`;
  }
  
  // Radius variables
  if (value.match(/^\d+(\.\d+)?(px|rem|%|em)$/) && (name.includes('radius') || name.includes('rounded'))) {
    return `--radius-${getSize(name, value)}`;
  }
  
  // Z-index variables
  if (value.match(/^\d+$/) && (name.includes('z') || name.includes('layer'))) {
    if (name.includes('modal')) return '--z-modal';
    if (name.includes('dropdown')) return '--z-dropdown';
    if (name.includes('tooltip')) return '--z-tooltip';
    if (name.includes('overlay')) return '--z-overlay';
    if (name.includes('header')) return '--z-header';
    if (name.includes('footer')) return '--z-footer';
  }
  
  // Default: clean up the existing name
  return `--${name.replace(/[-_]+/g, '-').toLowerCase()}`;
}

/**
 * Helper functions for generating suggestions
 */
function getModifier(name) {
  if (name.includes('primary')) return 'primary';
  if (name.includes('secondary')) return 'secondary';
  if (name.includes('muted')) return 'muted';
  if (name.includes('light')) return 'light';
  if (name.includes('dark')) return 'dark';
  if (name.includes('base')) return 'base';
  if (name.includes('surface')) return 'surface';
  if (name.includes('overlay')) return 'overlay';
  return 'base';
}

function getSize(name, value) {
  // Based on value
  if (value) {
    const num = parseFloat(value);
    if (num <= 4) return 'xs';
    if (num <= 8) return 'sm';
    if (num <= 16) return 'md';
    if (num <= 24) return 'lg';
    if (num <= 32) return 'xl';
    if (num <= 48) return '2xl';
    return '3xl';
  }
  
  // Based on name
  if (name.includes('xs') || name.includes('tiny')) return 'xs';
  if (name.includes('sm') || name.includes('small')) return 'sm';
  if (name.includes('md') || name.includes('medium')) return 'md';
  if (name.includes('lg') || name.includes('large')) return 'lg';
  if (name.includes('xl') || name.includes('huge')) return 'xl';
  return 'md';
}

function getWeight(value) {
  const weight = value.toLowerCase();
  if (weight.includes('100') || weight.includes('thin')) return 'thin';
  if (weight.includes('200') || weight.includes('extralight')) return 'extralight';
  if (weight.includes('300') || weight.includes('light')) return 'light';
  if (weight.includes('400') || weight.includes('normal')) return 'normal';
  if (weight.includes('500') || weight.includes('medium')) return 'medium';
  if (weight.includes('600') || weight.includes('semibold')) return 'semibold';
  if (weight.includes('700') || weight.includes('bold')) return 'bold';
  if (weight.includes('800') || weight.includes('extrabold')) return 'extrabold';
  if (weight.includes('900') || weight.includes('black')) return 'black';
  return 'normal';
}

function getSpeed(value) {
  const num = parseFloat(value);
  if (value.includes('ms')) {
    if (num <= 150) return 'fast';
    if (num <= 300) return 'normal';
    if (num <= 500) return 'slow';
    return 'slower';
  } else {
    if (num <= 0.15) return 'fast';
    if (num <= 0.3) return 'normal';
    if (num <= 0.5) return 'slow';
    return 'slower';
  }
}

function getEasing(value) {
  if (value.includes('linear')) return 'linear';
  if (value.includes('ease-in-out')) return 'in-out';
  if (value.includes('ease-out')) return 'out';
  if (value.includes('ease-in')) return 'in';
  if (value.includes('cubic-bezier')) return 'custom';
  return 'default';
}

/**
 * Process CSS file
 */
async function processFile(filePath) {
  const content = await fs.readFile(filePath, 'utf8');
  const variables = extractVariables(content);
  
  stats.variablesFound += variables.size;
  
  const analysis = analyzeNaming(variables);
  let modifiedContent = content;
  
  // Apply replacements
  if (analysis.suggestions.size > 0 && !CONFIG.dryRun) {
    analysis.suggestions.forEach((newName, oldName) => {
      // Replace variable definitions
      const defPattern = new RegExp(`(${escapeRegex(oldName)})\\s*:`, 'g');
      modifiedContent = modifiedContent.replace(defPattern, `${newName}:`);
      
      // Replace variable usages
      const usePattern = new RegExp(`var\\(${escapeRegex(oldName)}`, 'g');
      modifiedContent = modifiedContent.replace(usePattern, `var(${newName}`);
      
      stats.variablesOptimized++;
      
      // Track replacement
      if (!stats.replacements[filePath]) {
        stats.replacements[filePath] = [];
      }
      stats.replacements[filePath].push({ old: oldName, new: newName });
    });
    
    // Backup original file if requested
    if (CONFIG.backup) {
      const backupPath = path.join(CONFIG.backupDir, path.relative(CONFIG.sourceDir, filePath));
      const backupDir = path.dirname(backupPath);
      await fs.mkdir(backupDir, { recursive: true });
      await fs.copyFile(filePath, backupPath);
    }
    
    // Write modified content
    await fs.writeFile(filePath, modifiedContent);
  }
  
  // Track inconsistencies
  if (analysis.poorlyNamed.length > 0) {
    stats.inconsistencies.push({
      file: filePath,
      poorly: analysis.poorlyNamed,
      suggestions: Object.fromEntries(analysis.suggestions)
    });
  }
  
  return {
    filePath,
    totalVariables: variables.size,
    wellNamed: analysis.wellNamed.length,
    poorlyNamed: analysis.poorlyNamed.length,
    optimized: analysis.suggestions.size
  };
}

/**
 * Escape regex special characters
 */
function escapeRegex(str) {
  return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

/**
 * Process all files
 */
async function processAllFiles() {
  console.log('🎨 Optimizing CSS variable naming conventions...\n');
  
  const files = await getCSSFiles();
  console.log(`📁 Found ${files.length} CSS files\n`);
  
  const results = [];
  
  for (const file of files) {
    try {
      const result = await processFile(file);
      results.push(result);
      stats.filesProcessed++;
      
      if (CONFIG.verbose || result.optimized > 0) {
        console.log(`✅ ${path.basename(file)}: ${result.optimized} variables optimized`);
        if (result.poorlyNamed > 0) {
          console.log(`   ⚠️  ${result.poorlyNamed} poorly named variables found`);
        }
      }
    } catch (error) {
      console.error(`❌ ${path.basename(file)}: ${error.message}`);
    }
  }
  
  // Save report
  await saveReport(results);
  
  // Print summary
  printSummary();
}

/**
 * Save report
 */
async function saveReport(results) {
  const report = {
    timestamp: new Date().toISOString(),
    mode: CONFIG.dryRun ? 'dry-run' : 'applied',
    summary: {
      filesProcessed: stats.filesProcessed,
      variablesFound: stats.variablesFound,
      variablesOptimized: stats.variablesOptimized,
      filesWithInconsistencies: stats.inconsistencies.length
    },
    namingConventions: Object.entries(NAMING_CONVENTIONS).map(([key, conv]) => ({
      category: key,
      convention: conv.convention,
      examples: conv.examples
    })),
    files: results,
    inconsistencies: stats.inconsistencies,
    replacements: stats.replacements
  };
  
  const reportPath = CONFIG.dryRun 
    ? 'css-variables-analysis.json'
    : 'css-variables-optimized.json';
    
  await fs.writeFile(reportPath, JSON.stringify(report, null, 2));
  console.log(`\n📄 Report saved to: ${reportPath}`);
}

/**
 * Print summary
 */
function printSummary() {
  console.log('\n' + '='.repeat(60));
  console.log('🎨 CSS VARIABLE OPTIMIZATION SUMMARY');
  console.log('='.repeat(60));
  console.log(`Files processed: ${stats.filesProcessed}`);
  console.log(`Variables found: ${stats.variablesFound}`);
  console.log(`Variables optimized: ${stats.variablesOptimized}`);
  console.log(`Files with inconsistencies: ${stats.inconsistencies.length}`);
  
  if (CONFIG.dryRun) {
    console.log('\n⚠️  DRY RUN MODE - No files were modified');
    console.log('Remove --dry-run flag to apply changes');
  }
  
  if (stats.inconsistencies.length > 0 && CONFIG.verbose) {
    console.log('\n📋 Top inconsistencies:');
    stats.inconsistencies.slice(0, 5).forEach(inc => {
      console.log(`\n${path.basename(inc.file)}:`);
      Object.entries(inc.suggestions).slice(0, 3).forEach(([old, suggested]) => {
        console.log(`  ${old} → ${suggested}`);
      });
    });
  }
}

// CLI
async function main() {
  const args = process.argv.slice(2);
  
  if (args.includes('--help')) {
    console.log(`
CSS Variable Naming Optimizer

Usage:
  node optimize-css-variables.js [options]

Options:
  --dry-run       Analyze without modifying files
  --backup        Backup original files before modifying
  --verbose       Show detailed output
  --source DIR    Source directory (default: src)
  --help          Show this help

Examples:
  node optimize-css-variables.js --dry-run
  node optimize-css-variables.js --backup --verbose
  node optimize-css-variables.js --source styles
    `);
    process.exit(0);
  }
  
  // Parse arguments
  CONFIG.dryRun = args.includes('--dry-run');
  CONFIG.backup = args.includes('--backup');
  CONFIG.verbose = args.includes('--verbose');
  
  const sourceIndex = args.indexOf('--source');
  if (sourceIndex !== -1 && args[sourceIndex + 1]) {
    CONFIG.sourceDir = args[sourceIndex + 1];
  }
  
  await processAllFiles();
}

// Run if executed directly
if (require.main === module) {
  main().catch(console.error);
}

module.exports = { extractVariables, analyzeNaming, generateSuggestion };