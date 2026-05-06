#!/usr/bin/env node

const fs = require('fs').promises;
const path = require('path');
const glob = require('glob');
const postcss = require('postcss');
const purgecss = require('@fullhuman/postcss-purgecss');

// Configuration
const CONFIG = {
  content: [
    './src/**/*.{js,jsx,ts,tsx}',
    './src/**/*.html',
    './public/index.html'
  ],
  css: [
    './src/**/*.css',
    './src/**/*.module.css'
  ],
  output: './dist/css-optimized',
  safelist: {
    standard: [
      /^nprogress/,
      /^react-select/,
      /^react-datepicker/,
      /^Toastify/,
      /^modal/,
      /^dropdown/,
      /^tooltip/,
      /^popover/,
      /^carousel/,
      /^accordion/,
      /^tab/,
      /^nav/,
      /^pagination/,
      /^breadcrumb/,
      /^badge/,
      /^alert/,
      /^progress/,
      /^spinner/,
      /^placeholder/,
      /^offcanvas/,
      /^toast/
    ],
    deep: [
      /^dark/,
      /^light/,
      /^theme/,
      /^bg-/,
      /^text-/,
      /^border-/,
      /^hover:/,
      /^focus:/,
      /^active:/,
      /^disabled:/,
      /^group-hover:/,
      /^sm:/,
      /^md:/,
      /^lg:/,
      /^xl:/,
      /^2xl:/
    ],
    greedy: [
      /^animate-/,
      /^transition-/,
      /^duration-/,
      /^ease-/,
      /^delay-/
    ]
  },
  keyframes: true,
  fontFace: true,
  variables: true,
  rejected: true,
  rejectedOutput: './dist/css-rejected'
};

// Statistics
const stats = {
  filesProcessed: 0,
  classesRemoved: 0,
  classesPrreserved: 0,
  originalSize: 0,
  optimizedSize: 0,
  unusedSelectors: [],
  preservedSelectors: []
};

/**
 * Extract all used classes from JavaScript/TypeScript files
 */
async function extractUsedClasses() {
  const usedClasses = new Set();
  const classPatterns = [
    // className="..."
    /className\s*=\s*["']([^"']+)["']/g,
    // className={`...`}
    /className\s*=\s*\{[`]([^`]+)[`]\}/g,
    // className={styles.xxx}
    /className\s*=\s*\{styles\.(\w+)\}/g,
    // className={cx(...)}
    /className\s*=\s*\{cx\(([^)]+)\)\}/g,
    // classList.add/remove/toggle
    /classList\.(add|remove|toggle)\(['"]([^'"]+)['"]\)/g,
    // Direct style references
    /styles\.(\w+)/g,
    // CSS Module imports
    /from\s+['"]([^'"]+\.module\.css)['"]/g
  ];

  const files = await getJSFiles();
  
  for (const file of files) {
    const content = await fs.readFile(file, 'utf8');
    
    classPatterns.forEach(pattern => {
      const matches = content.matchAll(pattern);
      for (const match of matches) {
        if (match[1]) {
          // Split on spaces for multiple classes
          match[1].split(/\s+/).forEach(cls => {
            if (cls && !cls.startsWith('{') && !cls.includes('$')) {
              usedClasses.add(cls);
            }
          });
        }
      }
    });

    // Extract dynamic class patterns
    extractDynamicPatterns(content, usedClasses);
  }

  return usedClasses;
}

/**
 * Extract dynamic class patterns
 */
function extractDynamicPatterns(content, usedClasses) {
  // Common dynamic patterns
  const dynamicPatterns = [
    // Conditional classes
    /\$\{([^}]+)\s*\?\s*['"]([^'"]+)['"]\s*:\s*['"]([^'"]*)['"]\}/g,
    // Template literals with variables
    /[`]([^`]*\$\{[^}]+\}[^`]*)[`]/g,
    // Object-based class names
    /\{\s*(['"]?)(\w+)\1\s*:\s*true\s*\}/g
  ];

  dynamicPatterns.forEach(pattern => {
    const matches = content.matchAll(pattern);
    for (const match of matches) {
      if (match[2]) {
        match[2].split(/\s+/).forEach(cls => {
          if (cls) usedClasses.add(cls);
        });
      }
      if (match[3]) {
        match[3].split(/\s+/).forEach(cls => {
          if (cls) usedClasses.add(cls);
        });
      }
    }
  });
}

/**
 * Get all JavaScript/TypeScript files
 */
async function getJSFiles() {
  return new Promise((resolve, reject) => {
    glob('{src,pages,components}/**/*.{js,jsx,ts,tsx}', (err, files) => {
      if (err) reject(err);
      else resolve(files);
    });
  });
}

/**
 * Get all CSS files
 */
async function getCSSFiles() {
  return new Promise((resolve, reject) => {
    glob('src/**/*.{css,module.css}', (err, files) => {
      if (err) reject(err);
      else resolve(files);
    });
  });
}

/**
 * Analyze CSS file for unused selectors
 */
async function analyzeCSSFile(filePath, usedClasses) {
  const content = await fs.readFile(filePath, 'utf8');
  const originalSize = Buffer.byteLength(content, 'utf8');
  
  stats.originalSize += originalSize;

  const result = await postcss([
    purgecss({
      content: CONFIG.content,
      css: [filePath],
      defaultExtractor: content => {
        // Enhanced extractor for various patterns
        const broadMatches = content.match(/[^<>"'`\s]*[^<>"'`\s:]/g) || [];
        const innerMatches = content.match(/[^<>"'`\s.(){}[\]#=%]*[^<>"'`\s.(){}[\]#=%:]/g) || [];
        return broadMatches.concat(innerMatches);
      },
      safelist: CONFIG.safelist,
      keyframes: CONFIG.keyframes,
      fontFace: CONFIG.fontFace,
      variables: CONFIG.variables,
      rejected: CONFIG.rejected,
      rejectedCss: true
    })
  ]).process(content, { from: filePath });

  const optimizedSize = Buffer.byteLength(result.css, 'utf8');
  stats.optimizedSize += optimizedSize;

  // Parse CSS to find removed selectors
  const ast = postcss.parse(content);
  const optimizedAst = postcss.parse(result.css);
  
  const originalSelectors = new Set();
  const optimizedSelectors = new Set();

  ast.walkRules(rule => {
    originalSelectors.add(rule.selector);
  });

  optimizedAst.walkRules(rule => {
    optimizedSelectors.add(rule.selector);
  });

  const removedSelectors = [...originalSelectors].filter(sel => !optimizedSelectors.has(sel));
  stats.unusedSelectors.push(...removedSelectors);
  stats.classesRemoved += removedSelectors.length;
  stats.classesPrreserved += optimizedSelectors.size;

  return {
    filePath,
    originalSize,
    optimizedSize,
    savings: originalSize - optimizedSize,
    savingsPercent: ((originalSize - optimizedSize) / originalSize * 100).toFixed(2),
    removedSelectors,
    preservedSelectors: [...optimizedSelectors],
    css: result.css
  };
}

/**
 * Process all CSS files
 */
async function processAllFiles() {
  console.log('🌳 Starting CSS tree shaking...\n');
  console.log('📋 Extracting used classes from JavaScript files...');

  const usedClasses = await extractUsedClasses();
  console.log(`✅ Found ${usedClasses.size} used classes\n`);

  const cssFiles = await getCSSFiles();
  console.log(`📁 Processing ${cssFiles.length} CSS files...\n`);

  const results = [];
  stats.filesProcessed = 0;

  for (const file of cssFiles) {
    try {
      const result = await analyzeCSSFile(file, usedClasses);
      results.push(result);
      stats.filesProcessed++;

      // Save optimized file
      const outputPath = path.join(CONFIG.output, path.relative('src', file));
      const outputDir = path.dirname(outputPath);
      await fs.mkdir(outputDir, { recursive: true });
      await fs.writeFile(outputPath, result.css);

      console.log(`✅ ${path.basename(file)}: ${result.savingsPercent}% reduction (${formatBytes(result.savings)} saved)`);
      
      if (result.removedSelectors.length > 0) {
        console.log(`   Removed ${result.removedSelectors.length} unused selectors`);
      }
    } catch (error) {
      console.error(`❌ ${path.basename(file)}: ${error.message}`);
    }
  }

  // Save detailed report
  await saveReport(results);
  
  // Print summary
  printSummary();
}

/**
 * Save detailed report
 */
async function saveReport(results) {
  const report = {
    timestamp: new Date().toISOString(),
    summary: {
      filesProcessed: stats.filesProcessed,
      totalOriginalSize: stats.originalSize,
      totalOptimizedSize: stats.optimizedSize,
      totalSavings: stats.originalSize - stats.optimizedSize,
      savingsPercent: ((stats.originalSize - stats.optimizedSize) / stats.originalSize * 100).toFixed(2),
      totalClassesRemoved: stats.classesRemoved,
      totalClassesPreserved: stats.classesPrreserved
    },
    files: results.map(r => ({
      path: r.filePath,
      originalSize: r.originalSize,
      optimizedSize: r.optimizedSize,
      savings: r.savings,
      savingsPercent: r.savingsPercent,
      selectorsRemoved: r.removedSelectors.length,
      selectorsPreserved: r.preservedSelectors.length
    })),
    unusedSelectors: [...new Set(stats.unusedSelectors)].sort(),
    config: CONFIG
  };

  await fs.mkdir(CONFIG.output, { recursive: true });
  await fs.writeFile(
    path.join(CONFIG.output, 'tree-shake-report.json'),
    JSON.stringify(report, null, 2)
  );

  // Save list of unused selectors for review
  if (CONFIG.rejected && report.unusedSelectors.length > 0) {
    await fs.mkdir(CONFIG.rejectedOutput, { recursive: true });
    await fs.writeFile(
      path.join(CONFIG.rejectedOutput, 'unused-selectors.txt'),
      report.unusedSelectors.join('\n')
    );
  }
}

/**
 * Print summary
 */
function printSummary() {
  const totalSavings = stats.originalSize - stats.optimizedSize;
  const savingsPercent = ((totalSavings / stats.originalSize) * 100).toFixed(2);

  console.log('\n' + '='.repeat(60));
  console.log('🌳 CSS TREE SHAKING SUMMARY');
  console.log('='.repeat(60));
  console.log(`Files processed: ${stats.filesProcessed}`);
  console.log(`Original size: ${formatBytes(stats.originalSize)}`);
  console.log(`Optimized size: ${formatBytes(stats.optimizedSize)}`);
  console.log(`Total savings: ${formatBytes(totalSavings)} (${savingsPercent}%)`);
  console.log(`Classes removed: ${stats.classesRemoved}`);
  console.log(`Classes preserved: ${stats.classesPrreserved}`);
  
  if (stats.unusedSelectors.length > 0) {
    console.log(`\n⚠️  Top unused selectors:`);
    const topUnused = [...new Set(stats.unusedSelectors)].slice(0, 10);
    topUnused.forEach(sel => {
      console.log(`   - ${sel}`);
    });
    if (stats.unusedSelectors.length > 10) {
      console.log(`   ... and ${stats.unusedSelectors.length - 10} more`);
    }
  }
}

/**
 * Format bytes
 */
function formatBytes(bytes) {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${(bytes / Math.pow(k, i)).toFixed(2)} ${sizes[i]}`;
}

/**
 * Aggressive mode - remove more aggressively
 */
async function aggressiveMode() {
  console.log('🔥 Running in AGGRESSIVE mode...\n');
  console.log('⚠️  Warning: This may remove styles that are dynamically added\n');

  // Update safelist to be more restrictive
  CONFIG.safelist.standard = CONFIG.safelist.standard.slice(0, 5);
  CONFIG.safelist.deep = [];
  CONFIG.safelist.greedy = [];

  await processAllFiles();
}

/**
 * Safe mode - preserve more styles
 */
async function safeMode() {
  console.log('🛡️  Running in SAFE mode...\n');

  // Expand safelist to be more permissive
  CONFIG.safelist.standard.push(
    /^js-/,
    /^is-/,
    /^has-/,
    /^no-/,
    /^with-/
  );

  await processAllFiles();
}

// CLI
async function main() {
  const args = process.argv.slice(2);

  if (args.includes('--help')) {
    console.log(`
CSS Tree Shaking Tool

Usage:
  node css-tree-shake.js [options]

Options:
  --aggressive    Remove more aggressively (may break dynamic styles)
  --safe          Preserve more styles (safer but less savings)
  --output DIR    Output directory (default: ./dist/css-optimized)
  --rejected      Save rejected CSS selectors
  --help          Show this help

Examples:
  node css-tree-shake.js
  node css-tree-shake.js --safe
  node css-tree-shake.js --aggressive --output ./build/css
    `);
    process.exit(0);
  }

  // Parse output directory
  const outputIndex = args.indexOf('--output');
  if (outputIndex !== -1 && args[outputIndex + 1]) {
    CONFIG.output = args[outputIndex + 1];
  }

  // Run appropriate mode
  if (args.includes('--aggressive')) {
    await aggressiveMode();
  } else if (args.includes('--safe')) {
    await safeMode();
  } else {
    await processAllFiles();
  }
}

// Run if executed directly
if (require.main === module) {
  main().catch(console.error);
}

module.exports = { extractUsedClasses, analyzeCSSFile, processAllFiles };