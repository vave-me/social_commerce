"use client";
import React, { useState, useEffect } from 'react';
import { useAuth } from '@/context/AuthContext';
import { useCreateLiveStream, useStartLiveStream, useStopLiveStream } from '@/hooks/useLiveStreaming';
import { streamingClient } from '@/api/client/streamingClient';
import styles from './BroadcastDashboard.module.css';

export default function BroadcastDashboard() {
  const { user } = useAuth();
  const [streamKey, setStreamKey] = useState('');
  const [showStreamKey, setShowStreamKey] = useState(false);
  const [isLive, setIsLive] = useState(false);
  const [currentStreamId, setCurrentStreamId] = useState(null);
  const [streamSettings, setStreamSettings] = useState({
    title: '',
    description: '',
    tags: [],
    isPrivate: false,
    category: 'general',
    thumbnail: null
  });
  const [tagInput, setTagInput] = useState('');
  const [copySuccess, setCopySuccess] = useState('');
  
  const createStream = useCreateLiveStream();
  const startStream = useStartLiveStream();
  const stopStream = useStopLiveStream();

  useEffect(() => {
    // Create stream on mount to get stream key
    if (user?.id && !streamKey) {
      createStream.mutate({
        title: 'My Stream',
        description: '',
        userId: user.id
      }, {
        onSuccess: (data) => {
          setStreamKey(data.streamKey);
          setCurrentStreamId(data.liveStreamId);
        }
      });
    }
  }, [user, streamKey]);

  const handleStartStream = async () => {
    if (!streamSettings.title.trim()) {
      alert('Please enter a stream title');
      return;
    }

    if (!currentStreamId || !streamKey) {
      alert('Please wait for stream key generation');
      return;
    }

    try {
      const result = await startStream.mutateAsync({
        streamId: currentStreamId,
        streamKey: streamKey
      });
      setIsLive(true);
      console.log('Stream started:', result);
    } catch (error) {
      console.error('Failed to start stream:', error);
      alert('Failed to start stream. Please try again.');
    }
  };

  const handleStopStream = async () => {
    if (!currentStreamId) return;
    
    try {
      await stopStream.mutateAsync(currentStreamId);
      setIsLive(false);
      setCurrentStreamId(null);
    } catch (error) {
      console.error('Failed to stop stream:', error);
      alert('Failed to stop stream. Please try again.');
    }
  };

  const copyToClipboard = (text, type) => {
    navigator.clipboard.writeText(text).then(() => {
      setCopySuccess(type);
      setTimeout(() => setCopySuccess(''), 2000);
    });
  };

  const handleAddTag = (e) => {
    if (e.key === 'Enter' && tagInput.trim()) {
      e.preventDefault();
      if (!streamSettings.tags.includes(tagInput.trim())) {
        setStreamSettings({
          ...streamSettings,
          tags: [...streamSettings.tags, tagInput.trim()]
        });
      }
      setTagInput('');
    }
  };

  const removeTag = (tagToRemove) => {
    setStreamSettings({
      ...streamSettings,
      tags: streamSettings.tags.filter(tag => tag !== tagToRemove)
    });
  };

  const categories = [
    'general', 'gaming', 'music', 'sports', 'education',
    'technology', 'art', 'cooking', 'fitness', 'travel'
  ];

  return (
    <div className={styles.dashboard}>
      <div className={styles.header}>
        <h1>Broadcast Dashboard</h1>
        {isLive && (
          <div className={styles.liveStatus}>
            <span className={styles.liveDot}></span>
            You are live!
          </div>
        )}
      </div>
      
      <div className={styles.content}>
        <div className={styles.mainSection}>
          <div className={styles.card}>
            <h2>Stream Settings</h2>
            
            <div className={styles.formGroup}>
              <label htmlFor="title">Stream Title *</label>
              <input
                id="title"
                type="text"
                placeholder="Enter your stream title"
                value={streamSettings.title}
                onChange={(e) => setStreamSettings({...streamSettings, title: e.target.value})}
                className={styles.input}
                disabled={isLive}
                maxLength={100}
              />
              <span className={styles.charCount}>
                {streamSettings.title.length}/100
              </span>
            </div>

            <div className={styles.formGroup}>
              <label htmlFor="description">Description</label>
              <textarea
                id="description"
                placeholder="Tell viewers what your stream is about"
                value={streamSettings.description}
                onChange={(e) => setStreamSettings({...streamSettings, description: e.target.value})}
                className={styles.textarea}
                disabled={isLive}
                maxLength={500}
              />
              <span className={styles.charCount}>
                {streamSettings.description.length}/500
              </span>
            </div>

            <div className={styles.formGroup}>
              <label htmlFor="category">Category</label>
              <select
                id="category"
                value={streamSettings.category}
                onChange={(e) => setStreamSettings({...streamSettings, category: e.target.value})}
                className={styles.select}
                disabled={isLive}
              >
                {categories.map(cat => (
                  <option key={cat} value={cat}>
                    {cat.charAt(0).toUpperCase() + cat.slice(1)}
                  </option>
                ))}
              </select>
            </div>

            <div className={styles.formGroup}>
              <label htmlFor="tags">Tags</label>
              <div className={styles.tagsContainer}>
                {streamSettings.tags.map(tag => (
                  <span key={tag} className={styles.tag}>
                    {tag}
                    {!isLive && (
                      <button 
                        onClick={() => removeTag(tag)}
                        className={styles.removeTag}
                      >
                        ×
                      </button>
                    )}
                  </span>
                ))}
                {!isLive && streamSettings.tags.length < 5 && (
                  <input
                    type="text"
                    placeholder="Add tag and press Enter"
                    value={tagInput}
                    onChange={(e) => setTagInput(e.target.value)}
                    onKeyDown={handleAddTag}
                    className={styles.tagInput}
                  />
                )}
              </div>
            </div>

            <div className={styles.formGroup}>
              <label className={styles.checkboxLabel}>
                <input
                  type="checkbox"
                  checked={streamSettings.isPrivate}
                  onChange={(e) => setStreamSettings({...streamSettings, isPrivate: e.target.checked})}
                  disabled={isLive}
                />
                <span>Private stream (requires invitation)</span>
              </label>
            </div>
          </div>

          <div className={styles.controls}>
            {!isLive ? (
              <button 
                onClick={handleStartStream}
                className={styles.startButton}
                disabled={!streamSettings.title || startStream.isLoading}
              >
                {startStream.isLoading ? 'Starting...' : 'Start Streaming'}
              </button>
            ) : (
              <button 
                onClick={handleStopStream}
                className={styles.stopButton}
                disabled={stopStream.isLoading}
              >
                {stopStream.isLoading ? 'Stopping...' : 'Stop Streaming'}
              </button>
            )}
          </div>
        </div>

        <div className={styles.sideSection}>
          <div className={styles.card}>
            <h2>Stream Key & URLs</h2>
            
            <div className={styles.keySection}>
              <label>Your Stream Key</label>
              <div className={styles.keyInput}>
                <input 
                  type={showStreamKey ? 'text' : 'password'}
                  value={streamKey} 
                  readOnly 
                  className={styles.input}
                />
                <button 
                  onClick={() => setShowStreamKey(!showStreamKey)}
                  className={styles.toggleButton}
                >
                  {showStreamKey ? 'Hide' : 'Show'}
                </button>
                <button 
                  onClick={() => copyToClipboard(streamKey, 'key')}
                  className={styles.copyButton}
                >
                  {copySuccess === 'key' ? '✓' : 'Copy'}
                </button>
              </div>
              <p className={styles.warning}>
                ⚠️ Keep your stream key private. Anyone with this key can stream to your channel.
              </p>
            </div>
            
            <div className={styles.urlSection}>
              <h3>Streaming Software Setup</h3>
              
              <div className={styles.urlGroup}>
                <label>RTMP URL</label>
                <div className={styles.urlInput}>
                  <code>rtmp://localhost:1935/live</code>
                  <button 
                    onClick={() => copyToClipboard('rtmp://localhost:1935/live', 'rtmp')}
                    className={styles.copyButton}
                  >
                    {copySuccess === 'rtmp' ? '✓' : 'Copy'}
                  </button>
                </div>
              </div>

              <div className={styles.urlGroup}>
                <label>SRT URL (Low Latency)</label>
                <div className={styles.urlInput}>
                  <code>srt://localhost:4578?streamid={streamKey}</code>
                  <button 
                    onClick={() => copyToClipboard(`srt://localhost:4578?streamid=${streamKey}`, 'srt')}
                    className={styles.copyButton}
                  >
                    {copySuccess === 'srt' ? '✓' : 'Copy'}
                  </button>
                </div>
              </div>

              <div className={styles.urlGroup}>
                <label>Stream Key (for OBS/Streamlabs)</label>
                <div className={styles.urlInput}>
                  <code>{streamKey}</code>
                  <button 
                    onClick={() => copyToClipboard(streamKey, 'obs')}
                    className={styles.copyButton}
                  >
                    {copySuccess === 'obs' ? '✓' : 'Copy'}
                  </button>
                </div>
              </div>
            </div>

            <div className={styles.helpSection}>
              <h3>Quick Setup Guide</h3>
              <ol className={styles.helpList}>
                <li>Open your streaming software (OBS, Streamlabs, etc.)</li>
                <li>Go to Settings → Stream</li>
                <li>Select "Custom" as the service</li>
                <li>Enter the RTMP URL and Stream Key</li>
                <li>Configure your video/audio settings</li>
                <li>Click "Start Streaming" in OBS</li>
                <li>Then click "Start Streaming" above</li>
              </ol>
            </div>
          </div>

          {isLive && currentStreamId && (
            <div className={styles.card}>
              <h3>Stream Preview</h3>
              <div className={styles.previewLink}>
                <a 
                  href={`/streams/${currentStreamId}`} 
                  target="_blank" 
                  rel="noopener noreferrer"
                  className={styles.viewStreamButton}
                >
                  View Your Stream →
                </a>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}