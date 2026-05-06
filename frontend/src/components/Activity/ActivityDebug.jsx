"use client";
import React, { useState, useEffect } from 'react';
import { useAuth } from '../../context/AuthContext';
import { getActivity, createActivity, getInteractions } from '../../api/client/activityApi';
import styles from './ActivityDebug.module.css';

/**
 * ActivityDebug Component - Comprehensive debugging for activity issues
 * Only renders in development mode
 */
const ActivityDebug = () => {
    const { user } = useAuth();
    const [debugInfo, setDebugInfo] = useState({
        user: null,
        userId: null,
        apiTests: {},
        errors: [],
        loading: false
    });
    // Only show in development
    if (process.env.NODE_ENV !== 'development') {
        return null;
    }
    const runAPITests = async () => {
        if (!user) return;
        setDebugInfo(prev => ({ ...prev, loading: true, errors: [] }));
        const userId = user.userId || user.id;
        const tests = {};
        const errors = [];
        try {
            // Test 1: Get Interactions (need to get activity first)
            try {
                // First get the user's activity
                const activityResponse = await getActivity(userId);
                const activityId = activityResponse?.activityId;
                
                if (activityId) {
                    // Then get interactions for that activity
                    const interactionsResponse = await getInteractions(activityId);
                    tests.getInteractions = {
                        success: true,
                        response: interactionsResponse,
                        interactionsCount: interactionsResponse?.interactions?.length || 0
                    };
                } else {
                    tests.getInteractions = { 
                        success: false, 
                        error: 'No activityId found for user' 
                    };
                }
            } catch (error) {
                tests.getInteractions = { success: false, error: error.message };
                errors.push(`getInteractions: ${error.message}`);
            }
            // Test 2: Get Activity (by userId)
            try {
                const activityResponse = await getActivity(userId);
                tests.getActivity = {
                    success: true,
                    response: activityResponse
                };
            } catch (error) {
                tests.getActivity = { success: false, error: error.message };
                errors.push(`getActivity: ${error.message}`);
            }
            // Test 3: Create Activity (if needed)
            try {
                const createResponse = await createActivity(userId);
                tests.createActivity = {
                    success: true,
                    response: createResponse
                };
            } catch (error) {
                tests.createActivity = { success: false, error: error.message };
                errors.push(`createActivity: ${error.message}`);
            }
        } catch (globalError) {
            errors.push(`Global error: ${globalError.message}`);
        }
        setDebugInfo(prev => ({
            ...prev,
            user,
            userId,
            apiTests: tests,
            errors,
            loading: false
        }));
    };
    useEffect(() => {
        if (user) {
            runAPITests();
        }
    }, [user]);
    const { user: debugUser, userId, apiTests, errors, loading } = debugInfo;
    return (
        <div className={styles.debugPanel}>
            <div className={styles.debugHeader}>
                🔧 Activity Debug Panel
            </div>
            <div className={styles.debugInfo}>
                <span className={styles.debugLabel}>User:</span> {debugUser ? `${debugUser.userId || debugUser.id} (${debugUser.email})` : 'Not logged in'}
            </div>
            <div className={styles.debugInfo}>
                <span className={styles.debugLabel}>User ID:</span> {userId || 'N/A'}
            </div>
            {loading && (
                <div className={styles.loadingText}>⏳ Running API tests...</div>
            )}
            {errors.length > 0 && (
                <div className={styles.errorsSection}>
                    <div className={styles.errorHeader}>Errors:</div>
                    {errors.map((error, index) => (
                        <div key={index} className={styles.errorItem}>
                            • {error}
                        </div>
                    ))}
                </div>
            )}
            <div className={styles.apiTestsSection}>
                <span className={styles.debugLabel}>API Tests:</span>
                {Object.entries(apiTests).map(([testName, result]) => (
                    <div key={testName} className={styles.apiTest}>
                        <span className={result.success ? styles.testSuccess : styles.testFailed}>
                            {result.success ? '✅' : '❌'} {testName}
                        </span>
                        {result.success && result.response && (
                            <div className={styles.testDetails}>
                                {testName === 'getInteractions' && `(${result.interactionsCount} interactions)`}
                                {testName === 'getActivity' && result.response.activityId && `(ID: ${result.response.activityId})`}
                                {testName === 'createActivity' && result.response.id && `(ID: ${result.response.id})`}
                            </div>
                        )}
                    </div>
                ))}
            </div>
            <button 
                onClick={runAPITests}
                disabled={loading || !user}
                className={styles.runButton}
            >
                {loading ? 'Testing...' : 'Run API Tests'}
            </button>
        </div>
    );
};
export default ActivityDebug; 