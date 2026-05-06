"use client";
import React, { useState, useRef, useCallback, useEffect } from "react";
import { useRouter } from "next/navigation";
import { Search } from "@/icons";
import styles from "./SearchBar.module.css";

const SearchBar = ({ 
    placeholder = "Search for matches, teams, players...", 
    onSearch, 
    className = "",
    // Props for catalog variant
    variant = "header",
    value = "",
    onChange = null,
    controlledMode = false
}) => {
    const [searchQuery, setSearchQuery] = useState(value || "");
    const [isFocused, setIsFocused] = useState(false);
    const inputRef = useRef(null);
    const router = useRouter();
    
    // Sync controlled value
    useEffect(() => {
        if (controlledMode && value !== undefined) {
            setSearchQuery(value);
        }
    }, [value, controlledMode]);

    const handleSubmit = useCallback((e) => {
        e.preventDefault();
        if (searchQuery.trim()) {
            if (onSearch) {
                onSearch(searchQuery);
            } else {
                router.push(`/search?q=${encodeURIComponent(searchQuery)}`);
            }
            inputRef.current?.blur();
        }
    }, [searchQuery, onSearch, router]);

    const handleKeyDown = useCallback((e) => {
        if (e.key === 'Escape') {
            setSearchQuery("");
            inputRef.current?.blur();
        }
    }, []);

    return (
        <form 
            className={`${styles.searchContainer} ${styles[variant]} ${isFocused ? styles.focused : ''} ${className}`}
            onSubmit={handleSubmit}
            role="search"
        >
            <div className={styles.searchWrapper}>
                <Search size={20} className={styles.searchIcon} />
                <input
                    ref={inputRef}
                    type="text"
                    value={searchQuery}
                    onChange={(e) => {
                        const newValue = e.target.value;
                        setSearchQuery(newValue);
                        if (controlledMode && onChange) {
                            onChange(newValue);
                        }
                    }}
                    onFocus={() => setIsFocused(true)}
                    onBlur={() => setIsFocused(false)}
                    onKeyDown={handleKeyDown}
                    placeholder={placeholder}
                    className={styles.searchInput}
                    aria-label="Search"
                />
                {searchQuery && (
                    <button
                        type="submit"
                        className={styles.searchButton}
                        aria-label="Search"
                    >
                        <Search size={18} />
                    </button>
                )}
            </div>
        </form>
    );
};

export default SearchBar;