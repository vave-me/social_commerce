#!/usr/bin/env node

/**
 * CSS Analysis Script
 * Analyzes CSS files for duplicates, file sizes, and complexity
 */

const fs = require('fs');
const path = require('path');
const glob = require('glob');

// Configuration
const config = {
  srcDir: path.join(__dirname, '../src'),
  patterns: {
    css: '**/*.css',
    modules: '**/*.module.css'
  },
  thresholds: {
    fileSize: 50 * 1024, // 50KB
    selectors: 300,
    duplicates: 3
  }
};

// Analysis results
const results = {
  totalFiles: 0,
  totalSize: 0,
  largeFiles: [],
  duplicatePatterns: new Map(),
  complexSelectors: [],
  unusedVariables: []
};

// Utility functions
function getFileSize(filePath) {
  return fs.statSync(filePath).size;
}

function formatBytes(bytes) {
  return (bytes / 1024).toFixed(2) + 'KB';
}

function extractPatterns(content) {
  const patterns = {
    selectors: content.match(/\.[a-zA-Z][a-zA-Z0-9-_]*\s*{/g) || [],
    properties: content.match(/[a-zA-Z-]+:\s*[^;]+;/g) || [],
    colors: content.match(/#[0-9a-fA-F]{3,6}|rgb\([^)]+\)|rgba\([^)]+\)/g) || [],
    dimensions: content.match(/\d+px|\d+rem|\d+em/g) || [],
    animations: content.match(/@keyframes\s+[a-zA-Z-_]+/g) || []
  };
  return patterns;
}

function findDuplicates(patterns) {
  const duplicates = new Map();
  
  patterns.forEach((pattern, file) => {
    pattern.properties.forEach(prop => {
      const key = prop.trim();
      if (!duplicates.has(key)) {
        duplicates.set(key, []);
      }
      duplicates.get(key).push(file);
    });
  });
  
  // Filter to show only actual duplicates
  const actualDuplicates = new Map();
  duplicates.forEach((files, pattern) => {
    if (files.length >= config.thresholds.duplicates) {
      actualDuplicates.set(pattern, files);
    }
  });
  
  return actualDuplicates;
}

function analyzeComplexity(content, filePath) {
  const complexPatterns = [
    /:[a-z-]+\([^)]*\):[a-z-]+\([^)]*\)/g, // Multiple pseudo-classes
    /([.#][a-zA-Z0-9-_]+\s*){4,}/g, // Deep nesting
    /!important/g // Important usage
  ];
  
  const issues = [];
  complexPatterns.forEach((pattern, index) => {
    const matches = content.match(pattern);
    if (matches && matches.length > 0) {
      issues.push({
        file: filePath,
        type: ['multiple-pseudo', 'deep-nesting', 'important'][index],
        count: matches.length,
        examples: matches.slice(0, 3)
      });
    }
  });
  
  return issues;
}

// Main analysis function
async function analyzeCSSFiles() {
  console.log('🔍 Analyzing CSS files...\n');
  
  // Find all CSS files
  const cssFiles = glob.sync(path.join(config.srcDir, config.patterns.css));
  results.totalFiles = cssFiles.length;
  
  const filePatterns = new Map();
  
  // Analyze each file
  cssFiles.forEach(file => {
    const content = fs.readFileSync(file, 'utf8');
    const size = getFileSize(file);
    const relativePath = path.relative(config.srcDir, file);
    
    results.totalSize += size;
    
    // Check file size
    if (size > config.thresholds.fileSize) {
      results.largeFiles.push({
        path: relativePath,
        size: formatBytes(size)
      });
    }
    
    // Extract patterns
    const patterns = extractPatterns(content);
    filePatterns.set(relativePath, patterns);
    
    // Analyze complexity
    const complexityIssues = analyzeComplexity(content, relativePath);
    results.complexSelectors.push(...complexityIssues);
  });
  
  // Find duplicates across files
  results.duplicatePatterns = findDuplicates(filePatterns);
  
  // Generate report
  generateReport();
}

function generateReport() {
  console.log('📊 CSS Analysis Report');
  console.log('=====================\n');
  
  // Overview
  console.log('📈 Overview:');
  console.log(`  Total CSS files: ${results.totalFiles}`);
  console.log(`  Total size: ${formatBytes(results.totalSize)}`);
  console.log(`  Average file size: ${formatBytes(results.totalSize / results.totalFiles)}\n`);
  
  // Large files
  if (results.largeFiles.length > 0) {
    console.log('⚠️  Large Files (>' + formatBytes(config.thresholds.fileSize) + '):');
    results.largeFiles.sort((a, b) => parseFloat(b.size) - parseFloat(a.size));
    results.largeFiles.slice(0, 10).forEach(file => {
      console.log(`  ${file.size.padEnd(10)} ${file.path}`);
    });
    console.log('');
  }
  
  // Duplicate patterns
  const topDuplicates = Array.from(results.duplicatePatterns.entries())
    .sort((a, b) => b[1].length - a[1].length)
    .slice(0, 20);
    
  if (topDuplicates.length > 0) {
    console.log('🔁 Top Duplicate Patterns:');
    topDuplicates.forEach(([pattern, files]) => {
      console.log(`  "${pattern.substring(0, 50)}..." (${files.length} files)`);
    });
    console.log('');
  }
  
  // Complexity issues
  if (results.complexSelectors.length > 0) {
    console.log('🚨 Complexity Issues:');
    const groupedIssues = results.complexSelectors.reduce((acc, issue) => {
      if (!acc[issue.type]) acc[issue.type] = 0;
      acc[issue.type] += issue.count;
      return acc;
    }, {});
    
    Object.entries(groupedIssues).forEach(([type, count]) => {
      console.log(`  ${type}: ${count} occurrences`);
    });
    console.log('');
  }
  
  // Recommendations
  console.log('💡 Recommendations:');
  if (results.largeFiles.length > 0) {
    console.log('  • Consider splitting large CSS files');
  }
  if (topDuplicates.length > 10) {
    console.log('  • Extract common patterns to global styles');
  }
  if (results.complexSelectors.some(i => i.type === 'important')) {
    console.log('  • Reduce usage of !important');
  }
  console.log('\n✅ Analysis complete!');
  
  // Save detailed report
  const reportPath = path.join(__dirname, 'css-analysis-report.json');
  fs.writeFileSync(reportPath, JSON.stringify(results, null, 2));
  console.log(`\n📄 Detailed report saved to: ${reportPath}`);
}

// Run analysis
analyzeCSSFiles().catch(console.error);