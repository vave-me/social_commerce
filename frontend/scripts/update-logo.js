#!/usr/bin/env node

const fs = require('fs');
const path = require('path');
const { execSync } = require('child_process');

// Install sharp if not already installed
try {
  require.resolve('sharp');
} catch(e) {
  console.log('Installing sharp...');
  execSync('npm install sharp', { stdio: 'inherit' });
}

const sharp = require('sharp');

async function updateLogos() {
  const sourceLogo = path.join(__dirname, '../public/images/logo-premier-league.png');
  const publicDir = path.join(__dirname, '../public');

  if (!fs.existsSync(sourceLogo)) {
    console.error('Source logo not found:', sourceLogo);
    process.exit(1);
  }

  console.log('Creating logo variants from Premier League logo...');

  try {
    // Create favicon.ico (16x16, 32x32, 48x48)
    // Note: Creating proper .ico requires special handling, we'll create a 32x32 PNG and rename
    await sharp(sourceLogo)
      .resize(32, 32, { 
        fit: 'contain',
        background: { r: 255, g: 255, b: 255, alpha: 0 }
      })
      .png()
      .toFile(path.join(publicDir, 'favicon.png'));
    
    console.log('✓ Created favicon.png (32x32)');

    // Create logo192.png for PWA
    await sharp(sourceLogo)
      .resize(192, 192, { 
        fit: 'contain',
        background: { r: 255, g: 255, b: 255, alpha: 0 }
      })
      .png()
      .toFile(path.join(publicDir, 'logo192.png'));
    
    console.log('✓ Created logo192.png');

    // Create logo512.png for PWA
    await sharp(sourceLogo)
      .resize(512, 512, { 
        fit: 'contain',
        background: { r: 255, g: 255, b: 255, alpha: 0 }
      })
      .png()
      .toFile(path.join(publicDir, 'logo512.png'));
    
    console.log('✓ Created logo512.png');

    // Create apple-touch-icon.png
    await sharp(sourceLogo)
      .resize(180, 180, { 
        fit: 'contain',
        background: { r: 255, g: 255, b: 255, alpha: 0 }
      })
      .png()
      .toFile(path.join(publicDir, 'apple-touch-icon.png'));
    
    console.log('✓ Created apple-touch-icon.png');

    // Remove old logo files
    const oldLogos = [
      'images/logo-black.webp',
      'images/logo-vaveme.png'
    ];

    oldLogos.forEach(oldLogo => {
      const oldPath = path.join(publicDir, oldLogo);
      if (fs.existsSync(oldPath)) {
        fs.unlinkSync(oldPath);
        console.log(`✓ Removed old logo: ${oldLogo}`);
      }
    });

    // Note: favicon.ico would need special conversion tool
    // For now, we'll keep the existing favicon.ico or use favicon.png
    if (fs.existsSync(path.join(publicDir, 'favicon.ico'))) {
      console.log('⚠ Note: favicon.ico exists. Consider using online converter for better .ico file');
    }

    console.log('\n✅ Logo update complete!');
    console.log('\nNext steps:');
    console.log('1. Update manifest.json to reflect Premier League branding');
    console.log('2. Update any hardcoded references to old logos in the code');
    console.log('3. Consider converting favicon.png to favicon.ico using an online tool');

  } catch (error) {
    console.error('Error creating logos:', error);
    process.exit(1);
  }
}

updateLogos();