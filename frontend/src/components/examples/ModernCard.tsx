import React from 'react';
import Image from 'next/image';
import Link from 'next/link';
import styles from './ModernCard.module.css';

interface ModernCardProps {
  title: string;
  description: string;
  image?: string;
  badge?: string;
  link?: string;
  price?: number;
  rating?: number;
  isPremium?: boolean;
  onAction?: () => void;
}

/**
 * ModernCard Component
 * 
 * Example of a component using the new CSS architecture:
 * - Composes from global base classes
 * - Uses CSS variables for theming
 * - Follows accessibility best practices
 * - Responsive by default
 */
export const ModernCard: React.FC<ModernCardProps> = ({
  title,
  description,
  image,
  badge,
  link,
  price,
  rating,
  isPremium = false,
  onAction
}) => {
  const CardWrapper = link ? Link : 'div';
  const wrapperProps = link ? { href: link } : {};

  return (
    <CardWrapper {...wrapperProps} className={styles.card}>
      {/* Image Section */}
      <div className={styles.imageSection}>
        {image ? (
          <Image
            src={image}
            alt={title}
            fill
            className={styles.image}
            sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
          />
        ) : (
          <div className={styles.imagePlaceholder}>
            <svg width="48" height="48" fill="currentColor">
              <rect width="48" height="48" rx="8" />
            </svg>
          </div>
        )}
        
        {/* Badges */}
        <div className={styles.badges}>
          {isPremium && (
            <span className={`${styles.badge} ${styles.premiumBadge}`}>
              Premium
            </span>
          )}
          {badge && (
            <span className={styles.badge}>{badge}</span>
          )}
        </div>
      </div>

      {/* Content Section */}
      <div className={styles.content}>
        <h3 className={styles.title}>{title}</h3>
        
        {rating && (
          <div className={styles.rating}>
            {[...Array(5)].map((_, i) => (
              <svg
                key={i}
                className={`${styles.star} ${i < rating ? styles.starFilled : ''}`}
                width="16"
                height="16"
                fill="currentColor"
              >
                <path d="M8 .5l2.5 5.5H16l-4.5 3.5L13 15l-5-3.5L3 15l1.5-5.5L0 6h5.5z" />
              </svg>
            ))}
            <span className={styles.ratingText}>{rating.toFixed(1)}</span>
          </div>
        )}
        
        <p className={styles.description}>{description}</p>
        
        {/* Footer */}
        <div className={styles.footer}>
          {price !== undefined && (
            <div className={styles.price}>
              <span className={styles.currency}>£</span>
              <span className={styles.amount}>{price.toFixed(2)}</span>
            </div>
          )}
          
          {onAction && (
            <button
              className={styles.actionButton}
              onClick={(e) => {
                e.preventDefault();
                onAction();
              }}
              aria-label={`Action for ${title}`}
            >
              <svg width="20" height="20" fill="none" stroke="currentColor">
                <path d="M5 10h10m-5-5v10" strokeWidth="2" strokeLinecap="round" />
              </svg>
            </button>
          )}
        </div>
      </div>
    </CardWrapper>
  );
};

// Example usage
export const ModernCardExample = () => {
  return (
    <div className={styles.exampleGrid}>
      <ModernCard
        title="Premier Match"
        description="Liverpool vs Manchester United"
        badge="LIVE"
        rating={4.8}
        isPremium
        link="/matches/123"
      />
      
      <ModernCard
        title="Classic Highlights"
        description="Best goals from the 2023 season"
        image="/highlights.jpg"
        price={9.99}
        onAction={() => console.log('Purchase')}
      />
      
      <ModernCard
        title="Training Session"
        description="Exclusive behind-the-scenes footage"
        badge="NEW"
        link="/videos/456"
      />
    </div>
  );
};