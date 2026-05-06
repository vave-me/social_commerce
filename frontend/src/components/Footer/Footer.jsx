"use client";
import React, { useState, useEffect } from 'react';
import Link from 'next/link';
import { useTranslations } from 'next-intl';
import styles from './Footer.module.css';

const Footer = () => {
    const t = useTranslations('HomePage');
    const [mounted, setMounted] = useState(false);
    
    useEffect(() => {
        setMounted(true);
    }, []);
    
    return (
        <footer className={styles.footer}>
            <div className={styles.container}>
                <div className={styles.content}>
                    {/* Footer Links */}
                    <div className={styles.footerLinks}>
                        <Link href="/help" className={styles.footerLink}>
                            {t('help')}
                        </Link>
                        <span className={styles.separator}>|</span>
                        <Link href="/contact" className={styles.footerLink}>
                            {t('contact')}
                        </Link>
                        <span className={styles.separator}>|</span>
                        <Link href="/about" className={styles.footerLink}>
                            {t('about')}
                        </Link>
                        <span className={styles.separator}>|</span>
                        <Link href="/terms" className={styles.footerLink}>
                            {t('terms')}
                        </Link>
                        <span className={styles.separator}>|</span>
                        <Link href="/privacy" className={styles.footerLink}>
                            {t('privacy')}
                        </Link>
                    </div>
                    
                    {/* Copyright */}
                    <div className={styles.copyright} suppressHydrationWarning>
                        {mounted ? (
                            <>© 2025 premier goal. {t('allRightsReserved')}</>
                        ) : (
                            <>© 2025 premier goal. All Rights Reserved</>
                        )}
                    </div>
                    
                    {/* Powered By */}
                    <div className={styles.poweredBy}>
                        <span className={styles.poweredByText}>Powered by</span>
                        <a 
                            href="https://premier-goal.de"
                            target="_blank" 
                            rel="noopener noreferrer"
                            className={styles.vaveLink}
                        >
                            vave me
                        </a>
                    </div>
                </div>
            </div>
        </footer>
    );
};

export default Footer;