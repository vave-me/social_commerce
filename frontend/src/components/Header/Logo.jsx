"use client";
import React, { memo } from "react";
import Link from "next/link";
import Image from "next/image";
import styles from "./Logo.module.css";
import { LOGO_CONFIG } from "@/utils/imageConstants";

const Logo = memo(function Logo({ size = "default", aiMode = false }) {
    const containerClasses = [
        styles.logoContainer,
        styles[size],
        aiMode ? styles.aiMode : ''
    ].filter(Boolean).join(' ');
    
    const logoConfig = LOGO_CONFIG.PREMIER_LEAGUE;
    const dimensions = logoConfig.sizes[size] || logoConfig.sizes.default;
    
    return (
        <div className={containerClasses}>
            <Link href="/" className={styles.logoLink} aria-label={logoConfig.alt}>
                <div className={styles.logoImageWrapper}>
                    <Image
                        src={logoConfig.src}
                        alt={logoConfig.alt}
                        width={dimensions.width}
                        height={dimensions.height}
                        priority
                        className={styles.logoImage}
                    />
                    <div className={styles.logoTextWrapper}>
                        <span className={styles.logoText}>PREMIER GOAL</span>
                        <span className={styles.logoTagline}>PREMIER LEAGUE HUB</span>
                    </div>
                </div>
            </Link>
        </div>
    );
});
export default Logo;