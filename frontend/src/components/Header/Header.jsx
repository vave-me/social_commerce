"use client";
import React, { useCallback, useContext, useEffect, useReducer, useState, memo } from "react";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "../../context/AuthContext";
import { NavBarContext } from "../../context/NavBarContext";
import { useScrollNavigation } from "../../hooks/useScrollNavigation";
import { useDispatch, useSelector } from "react-redux";
import { useTranslations } from "next-intl";
import { Bell, Heart, MessageCircle, ShoppingBag, Plus, User, Menu, Search } from "@/icons";

// Child Components
import Logo from "./Logo";
import LogoMobile from "./LogoMobile";
import SearchBar from "./SearchBar";
import MobileNavMenu from "./MobileNavMenu";
import UserMenu from "./UserMenu";
import BottomNav from "./BottomNav";
import AddDropdown from "./AddDropdown";
import ModeSwitcher from "./ModeSwitcher";
import HeaderIcon from './HeaderIcon';
import { useBasket } from '../../hooks/useBasket';
import useWishlist from '../../hooks/useWishlist';
import UtilityBar from '../UtilityBar';

// Redux Actions
import {
    openAddJobModal,
    openAddPostModal,
    openAddProductModal,
    openAddPropertyModal,
    openAddVideoModal
} from "../../redux/slices/modalsSlice";

// App Mode selectors
import {
    selectIsAiMode,
    selectCurrentMode,
    switchToAiMode,
    APP_MODES
} from "../../redux/slices/appModeSlice";

// Styles
import styles from "./Header.module.css";

// Action map for opening modals
const addModalActions = {
    product: openAddProductModal,
    post: openAddPostModal,
    video: openAddVideoModal,
    property: openAddPropertyModal,
    job: openAddJobModal,
};

// Header state reducer
const headerReducer = (state, action) => {
    switch (action.type) {
        case 'TOGGLE_MOBILE_MENU':
            return { ...state, isMobileMenuOpen: !state.isMobileMenuOpen };
        case 'CLOSE_MOBILE_MENU':
            return { ...state, isMobileMenuOpen: false };
        case 'SET_SCROLLED':
            return { ...state, isScrolled: action.payload };
        case 'TOGGLE_AI_COPILOT':
            return { ...state, showAiCopilot: !state.showAiCopilot };
        case 'RESET_MENUS':
            return { ...state, isMobileMenuOpen: false };
        default:
            return state;
    }
};

const Header = memo(() => {
    const t = useTranslations('Header');
    const { showNavbars, isMobile } = useContext(NavBarContext);
    const { user, signOutUser, isLoading, authChecked } = useAuth();
    const router = useRouter();
    const pathname = usePathname();
    const reduxDispatch = useDispatch();

    // App mode selectors
    const isAiMode = useSelector(selectIsAiMode);
    const currentMode = useSelector(selectCurrentMode);
    const [showAddDropdown, setShowAddDropdown] = useState(false);
    
    // Get basket and wishlist counts
    const { itemCount: basketCount } = useBasket();
    const { totalItemsCount: wishlistCount } = useWishlist();

    // State management with reducer
    const [headerState, headerDispatch] = useReducer(headerReducer, {
        isMobileMenuOpen: false,
        isScrolled: false,
        showAiCopilot: false,
    });

    // Scroll-based navigation visibility (only on mobile)
    const { isNavVisible, isScrollingDown } = useScrollNavigation(80, 40);

    // Handle scroll effect for header shadow
    useEffect(() => {
        const handleScroll = () => {
            const scrollPosition = window.scrollY;
            headerDispatch({
                type: 'SET_SCROLLED',
                payload: scrollPosition > 20,
            });
        };
        window.addEventListener("scroll", handleScroll, { passive: true });
        return () => window.removeEventListener("scroll", handleScroll);
    }, []);

    // Reset mobile menu on route change
    useEffect(() => {
        if (headerState.isMobileMenuOpen) {
            headerDispatch({ type: 'RESET_MENUS' });
        }
    }, [pathname, headerState.isMobileMenuOpen]);

    // Dropdown handlers
    const toggleAddDropdown = useCallback(() => {
        setShowAddDropdown((prev) => !prev);
    }, []);

    const closeAddDropdown = useCallback(() => {
        setShowAddDropdown(false);
    }, []);

    // Refactored handler for triggering add modals
    const handleAdd = useCallback((type) => {
        const actionCreator = addModalActions[type];
        if (actionCreator) {
            reduxDispatch(actionCreator());
        }
        closeAddDropdown();
    }, [reduxDispatch, closeAddDropdown]);

    // Handle sign out
    const handleSignOut = useCallback(async () => {
        try {
            await signOutUser();
            router.push("/login");
        } catch (error) {
        // Handle error silently for better UX
        if (process.env.NODE_ENV === 'development') {
            console.error('Event handler error:', error);
        }
    }
    }, [signOutUser, router]);

    // Toggle AI Copilot
    const toggleAiCopilot = useCallback(() => {
        headerDispatch({ type: 'TOGGLE_AI_COPILOT' });
    }, []);

    // Hardcoded badge counts - replace with actual data source
    const badgeCounts = {
        messages: 5,
        notifications: 1,
        wishlist: 0,
    };

    // Visibility conditions
    const shouldShowHeader = !isMobile || showNavbars;
    const shouldShowBottomNav = isMobile && !headerState.isMobileMenuOpen;

    // Don't render header until authentication is checked
    if (!authChecked) {
        return null;
    }

    // Combine classes with conditional styles
    const headerClasses = [
        styles.container,
        headerState.isScrolled ? styles.scrolled : '',
        isAiMode ? styles.aiMode : '',
        isMobile && !isNavVisible ? styles.hidden : '',
        isMobile ? styles.mobileScrollable : ''
    ].filter(Boolean).join(' ');

    // AI Mode Minimal Header
    if (isAiMode) {
        return (
            <>
                {shouldShowHeader && (
                    <header className={headerClasses} role="banner">
                        <nav className={styles.topNav} role="navigation" aria-label={t('mainNavAriaLabel')}>
                            <div className={styles.aiModeHeader}>
                                <div className={styles.aiModeLogo}>
                                    {isMobile ? <LogoMobile aiMode={true} /> : <Logo aiMode={true} />}
                                </div>
                                <div className={styles.aiModeSwitcher}>
                                    <ModeSwitcher isMobile={isMobile} showSubtitles={false} compact={true} />
                                </div>
                                <div className={styles.aiModeUser}>
                                    <UserMenu
                                        user={user}
                                        handleSignOut={handleSignOut}
                                        isMobile={isMobile}
                                    />
                                </div>
                            </div>
                        </nav>
                    </header>
                )}
            </>
        );
    }

    // Classic Mode Header - Matching finalConceptTOP design
    return (
        <>
            {/* Utility Bar - Desktop only */}
            {!isMobile && <UtilityBar />}
            
            {shouldShowHeader && (
                <header className={headerClasses} role="banner">
                    <div className={styles.headerWrapper}>
                        <nav className={styles.topNav} role="navigation" aria-label={t('mainNavAriaLabel')}>
                            {isMobile ? (
                                /* Mobile Layout - Simplified with only search and profile */
                                <div className={styles.mobileHeader}>
                                    <div className={styles.mobileSearchWrapper}>
                                        <SearchBar />
                                    </div>
                                    <div className={styles.mobileProfileSection}>
                                        {!user ? (
                                            <button
                                                className={styles.mobileLoginButton}
                                                onClick={() => router.push('/login')}
                                                aria-label={t('loginButtonAriaLabel')}
                                            >
                                                <User size={24} />
                                            </button>
                                        ) : (
                                            <UserMenu
                                                user={user}
                                                handleSignOut={handleSignOut}
                                                isMobile={true}
                                            />
                                        )}
                                    </div>
                                </div>
                            ) : (
                                /* Desktop Layout - Matching finalConceptTOP */
                                <div className={styles.desktopHeader}>
                                    {/* Left: Logo */}
                                    <div className={styles.headerLeft}>
                                        <Logo />
                                    </div>

                                    {/* Center: Search Bar */}
                                    <div className={styles.headerCenter}>
                                        <SearchBar />
                                    </div>

                                    {/* Right: Actions */}
                                    <div className={styles.headerRight}>
                                        {/* Admin Create/Add Dropdown - Keeping for admin functionality */}
                                        {user && user.role === 'admin' && (
                                            <>
                                                <HeaderIcon
                                                    icon={Plus}
                                                    onClick={toggleAddDropdown}
                                                    ariaLabel={t('createContentAriaLabel')}
                                                    title={t('createButtonTooltip')}
                                                    className={styles.createButton}
                                                    isMobile={false}
                                                    ariaExpanded={showAddDropdown}
                                                    ariaHaspopup="true"
                                                />
                                                <AddDropdown
                                                    isOpen={showAddDropdown}
                                                    onClose={closeAddDropdown}
                                                    onAddProduct={() => handleAdd("product")}
                                                    onAddPost={() => handleAdd("post")}
                                                    onAddVideo={() => handleAdd("video")}
                                                    onAddVehicle={() => handleAdd("vehicle")}
                                                    onAddDeal={() => handleAdd("deal")}
                                                    onAddProperty={() => handleAdd("property")}
                                                    onAddService={() => handleAdd("service")}
                                                    onAddJob={() => handleAdd("job")}
                                                />
                                            </>
                                        )}

                                        {/* Cart - Always visible */}
                                        <HeaderIcon
                                            icon={ShoppingBag}
                                            onClick={() => router.push('/cart')}
                                            badge={basketCount}
                                            ariaLabel={t('cartButtonAriaLabel', { count: basketCount || 0 })}
                                            title={t('cart', 'Cart')}
                                            isMobile={false}
                                        />
                                        
                                        {/* Wishlist - Always visible */}
                                        <HeaderIcon
                                            icon={Heart}
                                            onClick={() => router.push('/wishlist')}
                                            badge={wishlistCount}
                                            ariaLabel={t('wishlistButtonAriaLabel', { count: wishlistCount || 0 })}
                                            title={t('wishlist', 'Wishlist')}
                                            isMobile={false}
                                        />

                                        {/* Show login button when not logged in */}
                                        {!user ? (
                                            <>
                                                <button
                                                    className={styles.loginButton}
                                                    onClick={() => router.push('/login')}
                                                    aria-label={t('loginButtonAriaLabel')}
                                                >
                                                    {t('login', 'Login')}
                                                </button>
                                            </>
                                        ) : (
                                            <>
                                                {/* Messages */}
                                                <HeaderIcon
                                                    icon={MessageCircle}
                                                    onClick={() => router.push('/messages')}
                                                    badge={badgeCounts.messages}
                                                    ariaLabel={t('messagesButtonAriaLabel', { count: badgeCounts.messages || 0 })}
                                                    title={t('messages')}
                                                    isMobile={false}
                                                />
                                                
                                                {/* Notifications */}
                                                <HeaderIcon
                                                    icon={Bell}
                                                    onClick={() => router.push('/notifications')}
                                                    badge={badgeCounts.notifications}
                                                    ariaLabel={t('notificationsButtonAriaLabel', { count: badgeCounts.notifications || 0 })}
                                                    title={t('notifications')}
                                                    isMobile={false}
                                                />

                                                {/* Profile/User Menu */}
                                                <UserMenu
                                                    user={user}
                                                    handleSignOut={handleSignOut}
                                                    isMobile={false}
                                                />
                                            </>
                                        )}
                                    </div>
                                </div>
                            )}
                        </nav>
                    </div>
                </header>
            )}

            {/* Bottom Navigation for Mobile - Only show in Classic mode */}
            {!isAiMode && shouldShowBottomNav && (
                <BottomNav
                    locationPath={pathname}
                    badgeCounts={badgeCounts}
                    onOpenAddDealModal={() => reduxDispatch(openAddDealModal())}
                    navConfig="default"
                />
            )}
        </>
    );
});

Header.displayName = 'Header';
export default Header;