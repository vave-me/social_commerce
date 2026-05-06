"use client";
import React, { useState, useEffect } from 'react';
import { useQuery, useMutation } from '@tanstack/react-query';
import { newStreamsApi } from '@/api/client/newStreamsApi';
import StreamPlayer from '@/components/VideoPlayer/StreamPlayer';
import StreamCard from './StreamCard';
import { useAuth } from '@/context/AuthContext';
import styles from './StreamsPage.module.css';

const StreamsPage = () => {
  const { user } = useAuth();
  const [selectedStream, setSelectedStream] = useState(null);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [streamForm, setStreamForm] = useState({
    title: '',
    description: '',
    competition: 'Premier League',
    home_team: '',
    away_team: ''
  });

  // Fetch catalog of streams
  const { data: catalogData, isLoading: catalogLoading, refetch: refetchCatalog } = useQuery({
    queryKey: ['streams', 'catalog'],
    queryFn: () => newStreamsApi.getCatalog({ page_size: 20 }),
    refetchInterval: 30000 // Refresh every 30 seconds
  });

  // Fetch active live streams
  const { data: liveStreamsData, isLoading: liveLoading } = useQuery({
    queryKey: ['streams', 'live', 'active'],
    queryFn: () => newStreamsApi.getActiveLiveStreams(),
    refetchInterval: 10000 // Refresh every 10 seconds
  });

  // Create live stream mutation
  const createStreamMutation = useMutation({
    mutationFn: (data) => newStreamsApi.createLiveStream(data),
    onSuccess: (data) => {
      console.log('Stream created:', data);
      setShowCreateModal(false);
      setStreamForm({
        title: '',
        description: '',
        competition: 'Premier League',
        home_team: '',
        away_team: ''
      });
      refetchCatalog();
      
      // Show stream key to user
      if (data.stream_key) {
        const instructions = newStreamsApi.getStreamKeyInstructions(data.stream_key);
        alert(`Stream created!\n\nRTMP Server: ${instructions.server}\nStream Key: ${instructions.streamKey}\n\nUse OBS or FFmpeg to start streaming.`);
      }
    },
    onError: (error) => {
      console.error('Failed to create stream:', error);
      alert('Failed to create stream. Please try again.');
    }
  });

  // Start live stream mutation
  const startStreamMutation = useMutation({
    mutationFn: ({ streamId, streamKey }) => newStreamsApi.startLiveStream(streamId, streamKey),
    onSuccess: () => {
      console.log('Stream started');
      refetchCatalog();
    },
    onError: (error) => {
      console.error('Failed to start stream:', error);
      alert('Failed to start stream. Please check your stream key.');
    }
  });

  // Stop live stream mutation
  const stopStreamMutation = useMutation({
    mutationFn: (streamId) => newStreamsApi.stopLiveStream(streamId),
    onSuccess: () => {
      console.log('Stream stopped');
      refetchCatalog();
    },
    onError: (error) => {
      console.error('Failed to stop stream:', error);
    }
  });

  // Handle stream creation
  const handleCreateStream = (e) => {
    e.preventDefault();
    createStreamMutation.mutate(streamForm);
  };

  // Handle form input changes
  const handleFormChange = (e) => {
    const { name, value } = e.target;
    setStreamForm(prev => ({
      ...prev,
      [name]: value
    }));
  };

  // Combine live and catalog streams
  const allStreams = [
    ...(liveStreamsData?.streams || []),
    ...(catalogData?.streams || [])
  ].filter((stream, index, self) => 
    index === self.findIndex((s) => s.id === stream.id)
  );

  return (
    <div className={styles.container}>
      {/* Header */}
      <div className={styles.header}>
        <h1>Live Streams</h1>
        {user && (
          <button 
            onClick={() => setShowCreateModal(true)}
            className={styles.createButton}
          >
            Start Live Stream
          </button>
        )}
      </div>

      {/* Live Streams Section */}
      {liveStreamsData?.streams?.length > 0 && (
        <section className={styles.section}>
          <h2 className={styles.sectionTitle}>
            <span className={styles.liveDot}></span>
            Live Now
          </h2>
          <div className={styles.streamGrid}>
            {liveStreamsData.streams.map(stream => (
              <div 
                key={stream.id} 
                onClick={() => setSelectedStream(stream)}
                className={styles.streamCardWrapper}
              >
                <StreamCard stream={{ ...stream, isLive: true }} />
              </div>
            ))}
          </div>
        </section>
      )}

      {/* All Streams Section */}
      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>All Streams</h2>
        {catalogLoading || liveLoading ? (
          <div className={styles.loading}>
            <div className={styles.spinner}></div>
            <p>Loading streams...</p>
          </div>
        ) : allStreams.length > 0 ? (
          <div className={styles.streamGrid}>
            {allStreams.map(stream => (
              <div 
                key={stream.id}
                onClick={() => setSelectedStream(stream)}
                className={styles.streamCardWrapper}
              >
                <StreamCard stream={stream} />
              </div>
            ))}
          </div>
        ) : (
          <div className={styles.emptyState}>
            <p>No streams available</p>
            {user && (
              <button 
                onClick={() => setShowCreateModal(true)}
                className={styles.createButton}
              >
                Create First Stream
              </button>
            )}
          </div>
        )}
      </section>

      {/* Stream Player Modal */}
      {selectedStream && (
        <div className={styles.modal} onClick={() => setSelectedStream(null)}>
          <div className={styles.modalContent} onClick={(e) => e.stopPropagation()}>
            <button 
              className={styles.closeButton}
              onClick={() => setSelectedStream(null)}
            >
              ✕
            </button>
            <h2>{selectedStream.title}</h2>
            <div className={styles.playerWrapper}>
              <StreamPlayer
                streamId={selectedStream.id}
                autoPlay={true}
                controls={true}
                onError={(error) => {
                  console.error('Player error:', error);
                  alert('Failed to load stream. The stream may not be live yet.');
                }}
              />
            </div>
            <div className={styles.streamInfo}>
              <p>{selectedStream.description}</p>
              {selectedStream.metadata && (
                <div className={styles.metadata}>
                  {selectedStream.metadata.competition && (
                    <span className={styles.badge}>{selectedStream.metadata.competition}</span>
                  )}
                  {selectedStream.metadata.home_team && selectedStream.metadata.away_team && (
                    <span className={styles.teams}>
                      {selectedStream.metadata.home_team} vs {selectedStream.metadata.away_team}
                    </span>
                  )}
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      {/* Create Stream Modal */}
      {showCreateModal && (
        <div className={styles.modal} onClick={() => setShowCreateModal(false)}>
          <div className={styles.modalContent} onClick={(e) => e.stopPropagation()}>
            <button 
              className={styles.closeButton}
              onClick={() => setShowCreateModal(false)}
            >
              ✕
            </button>
            <h2>Create Live Stream</h2>
            <form onSubmit={handleCreateStream} className={styles.form}>
              <div className={styles.formGroup}>
                <label htmlFor="title">Stream Title</label>
                <input
                  type="text"
                  id="title"
                  name="title"
                  value={streamForm.title}
                  onChange={handleFormChange}
                  required
                  placeholder="e.g., Manchester United vs Liverpool"
                />
              </div>

              <div className={styles.formGroup}>
                <label htmlFor="description">Description</label>
                <textarea
                  id="description"
                  name="description"
                  value={streamForm.description}
                  onChange={handleFormChange}
                  rows="3"
                  placeholder="Describe your stream..."
                />
              </div>

              <div className={styles.formGroup}>
                <label htmlFor="competition">Competition</label>
                <select
                  id="competition"
                  name="competition"
                  value={streamForm.competition}
                  onChange={handleFormChange}
                >
                  <option value="Premier League">Premier League</option>
                  <option value="Champions League">Champions League</option>
                  <option value="FA Cup">FA Cup</option>
                  <option value="General">General</option>
                </select>
              </div>

              <div className={styles.formRow}>
                <div className={styles.formGroup}>
                  <label htmlFor="home_team">Home Team (Optional)</label>
                  <input
                    type="text"
                    id="home_team"
                    name="home_team"
                    value={streamForm.home_team}
                    onChange={handleFormChange}
                    placeholder="e.g., Manchester United"
                  />
                </div>

                <div className={styles.formGroup}>
                  <label htmlFor="away_team">Away Team (Optional)</label>
                  <input
                    type="text"
                    id="away_team"
                    name="away_team"
                    value={streamForm.away_team}
                    onChange={handleFormChange}
                    placeholder="e.g., Liverpool"
                  />
                </div>
              </div>

              <div className={styles.formActions}>
                <button 
                  type="button" 
                  onClick={() => setShowCreateModal(false)}
                  className={styles.cancelButton}
                >
                  Cancel
                </button>
                <button 
                  type="submit"
                  className={styles.submitButton}
                  disabled={createStreamMutation.isLoading}
                >
                  {createStreamMutation.isLoading ? 'Creating...' : 'Create Stream'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default StreamsPage;