#!/usr/bin/env node

const fs = require('fs').promises;
const path = require('path');
const glob = require('glob');
const cssnano = require('cssnano');
const postcss = require('postcss');
const autoprefixer = require('autoprefixer');

// Configuration
const CONFIG = {
  sourceDir: 'src',
  outputDir: 'dist/css',
  extensions: ['css'],
  exclude: ['node_modules', 'dist', 'build'],
  preserveComments: false,
  cssnanoPreset: 'default',
  sourcemaps: process.env.NODE_ENV !== 'production'
};

// Statistics tracking
const stats = {
  filesProcessed: 0,
  totalOriginalSize: 0,
  totalMinifiedSize: 0,
  errors: []
};

/**
 * Get all CSS files in the project
 */
async function getCSSFiles() {
  return new Promise((resolve, reject) => {
    const pattern = `${CONFIG.sourceDir}/**/*.{${CONFIG.extensions.join(',')}}`;
    const options = {
      ignore: CONFIG.exclude.map(dir => `**/${dir}/**`)
    };

    glob(pattern, options, (err, files) => {
      if (err) reject(err);
      else resolve(files);
    });
  });
}

/**
 * Minify a single CSS file
 */
async function minifyCSS(filePath) {
  try {
    const content = await fs.readFile(filePath, 'utf8');
    const originalSize = Buffer.byteLength(content, 'utf8');

    // Process with PostCSS
    const result = await postcss([
      autoprefixer(),
      cssnano({
        preset: [CONFIG.cssnanoPreset, {
          discardComments: !CONFIG.preserveComments,
          normalizeWhitespace: true,
          normalizeUrl: true,
          reduceIdents: false, // Preserve class names for CSS Modules
          zindex: false, // Don't rebase z-index values
          cssDeclarationSorter: true,
          calc: true,
          colormin: true,
          convertValues: true,
          discardDuplicates: true,
          discardEmpty: true,
          mergeIdents: false, // Don't merge identical rules (breaks CSS Modules)
          mergeLonghand: true,
          mergeRules: true,
          minifyFontValues: true,
          minifyGradients: true,
          minifyParams: true,
          minifySelectors: true,
          normalizeCharset: true,
          normalizeDisplayValues: true,
          normalizePositions: true,
          normalizeRepeatStyle: true,
          normalizeString: true,
          normalizeTimingFunctions: true,
          normalizeUnicode: true,
          orderedValues: true,
          reduceTransforms: true,
          svgo: true,
          uniqueSelectors: true
        }]
      })
    ]).process(content, {
      from: filePath,
      to: filePath,
      map: CONFIG.sourcemaps ? { inline: false } : false
    });

    const minifiedSize = Buffer.byteLength(result.css, 'utf8');
    const savings = originalSize - minifiedSize;
    const savingsPercent = ((savings / originalSize) * 100).toFixed(2);

    // Update stats
    stats.filesProcessed++;
    stats.totalOriginalSize += originalSize;
    stats.totalMinifiedSize += minifiedSize;

    // Create output path
    const relativePath = path.relative(CONFIG.sourceDir, filePath);
    const outputPath = path.join(CONFIG.outputDir, relativePath);
    const outputDir = path.dirname(outputPath);

    // Ensure output directory exists
    await fs.mkdir(outputDir, { recursive: true });

    // Write minified file
    await fs.writeFile(outputPath, result.css);

    // Write sourcemap if enabled
    if (CONFIG.sourcemaps && result.map) {
      await fs.writeFile(`${outputPath}.map`, result.map.toString());
    }

    return {
      file: filePath,
      originalSize,
      minifiedSize,
      savings,
      savingsPercent
    };
  } catch (error) {
    stats.errors.push({ file: filePath, error: error.message });
    throw error;
  }
}

/**
 * Process all CSS files
 */
async function processAllFiles() {
  console.log('🚀 Starting CSS minification...\n');

  try {
    const files = await getCSSFiles();
    console.log(`Found ${files.length} CSS files to process\n`);

    const results = [];
    for (const file of files) {
      try {
        const result = await minifyCSS(file);
        results.push(result);
        console.log(`✅ ${path.basename(file)}: ${result.savingsPercent}% reduction (${formatBytes(result.savings)} saved)`);
      } catch (error) {
        console.error(`❌ ${path.basename(file)}: ${error.message}`);
      }
    }

    // Print summary
    printSummary();

    // Save detailed report
    await saveReport(results);

  } catch (error) {
    console.error('Fatal error:', error);
    process.exit(1);
  }
}

/**
 * Print summary statistics
 */
function printSummary() {
  const totalSavings = stats.totalOriginalSize - stats.totalMinifiedSize;
  const totalSavingsPercent = ((totalSavings / stats.totalOriginalSize) * 100).toFixed(2);

  console.log('\n' + '='.repeat(60));
  console.log('📊 MINIFICATION SUMMARY');
  console.log('='.repeat(60));
  console.log(`Files processed: ${stats.filesProcessed}`);
  console.log(`Original size: ${formatBytes(stats.totalOriginalSize)}`);
  console.log(`Minified size: ${formatBytes(stats.totalMinifiedSize)}`);
  console.log(`Total savings: ${formatBytes(totalSavings)} (${totalSavingsPercent}%)`);
  
  if (stats.errors.length > 0) {
    console.log(`\n⚠️  Errors: ${stats.errors.length}`);
    stats.errors.forEach(err => {
      console.log(`   - ${path.basename(err.file)}: ${err.error}`);
    });
  }
}

/**
 * Save detailed report to file
 */
async function saveReport(results) {
  const report = {
    timestamp: new Date().toISOString(),
    summary: {
      filesProcessed: stats.filesProcessed,
      totalOriginalSize: stats.totalOriginalSize,
      totalMinifiedSize: stats.totalMinifiedSize,
      totalSavings: stats.totalOriginalSize - stats.totalMinifiedSize,
      savingsPercent: ((stats.totalOriginalSize - stats.totalMinifiedSize) / stats.totalOriginalSize * 100).toFixed(2),
      errors: stats.errors.length
    },
    files: results.map(r => ({
      path: r.file,
      originalSize: r.originalSize,
      minifiedSize: r.minifiedSize,
      savings: r.savings,
      savingsPercent: parseFloat(r.savingsPercent)
    })),
    errors: stats.errors,
    config: CONFIG
  };

  const reportPath = path.join(CONFIG.outputDir, 'minification-report.json');
  await fs.mkdir(CONFIG.outputDir, { recursive: true });
  await fs.writeFile(reportPath, JSON.stringify(report, null, 2));
  
  console.log(`\n📄 Detailed report saved to: ${reportPath}`);
}

/**
 * Format bytes to human readable format
 */
function formatBytes(bytes) {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${(bytes / Math.pow(k, i)).toFixed(2)} ${sizes[i]}`;
}

/**
 * Watch mode for development
 */
async function watchMode() {
  const chokidar = require('chokidar');
  
  console.log('👀 Watching for CSS changes...\n');
  
  const watcher = chokidar.watch(`${CONFIG.sourceDir}/**/*.css`, {
    ignored: CONFIG.exclude.map(dir => `**/${dir}/**`),
    persistent: true,
    ignoreInitial: true
  });

  watcher.on('change', async (filePath) => {
    console.log(`📝 File changed: ${path.basename(filePath)}`);
    try {
      const result = await minifyCSS(filePath);
      console.log(`✅ Minified: ${result.savingsPercent}% reduction\n`);
    } catch (error) {
      console.error(`❌ Error: ${error.message}\n`);
    }
  });

  watcher.on('add', async (filePath) => {
    console.log(`➕ New file: ${path.basename(filePath)}`);
    try {
      const result = await minifyCSS(filePath);
      console.log(`✅ Minified: ${result.savingsPercent}% reduction\n`);
    } catch (error) {
      console.error(`❌ Error: ${error.message}\n`);
    }
  });
}

// Command line interface
async function main() {
  const args = process.argv.slice(2);
  
  if (args.includes('--help') || args.includes('-h')) {
    console.log(`
CSS Minification Tool

Usage:
  node minify-css.js [options]

Options:
  --watch, -w     Watch mode for development
  --output, -o    Output directory (default: dist/css)
  --source, -s    Source directory (default: src)
  --sourcemaps    Generate sourcemaps
  --help, -h      Show this help message

Examples:
  node minify-css.js
  node minify-css.js --watch
  node minify-css.js --output build/css --sourcemaps
    `);
    process.exit(0);
  }

  // Parse arguments
  if (args.includes('--watch') || args.includes('-w')) {
    await watchMode();
  } else {
    const outputIndex = args.findIndex(arg => arg === '--output' || arg === '-o');
    if (outputIndex !== -1 && args[outputIndex + 1]) {
      CONFIG.outputDir = args[outputIndex + 1];
    }

    const sourceIndex = args.findIndex(arg => arg === '--source' || arg === '-s');
    if (sourceIndex !== -1 && args[sourceIndex + 1]) {
      CONFIG.sourceDir = args[sourceIndex + 1];
    }

    if (args.includes('--sourcemaps')) {
      CONFIG.sourcemaps = true;
    }

    await processAllFiles();
  }
}

// Run if executed directly
if (require.main === module) {
  main().catch(console.error);
}

module.exports = { minifyCSS, getCSSFiles, processAllFiles };