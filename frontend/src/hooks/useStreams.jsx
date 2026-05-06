import { useQuery, useInfiniteQuery } from '@tanstack/react-query';
import { streamsApi } from '@/api/client/streamsApi';
import { useSelector } from 'react-redux';

export const useStreamsCatalog = (params = {}) => {
  return useQuery({
    queryKey: ['streams', 'catalog', params],
    queryFn: () => streamsApi.getCatalog(params),
    staleTime: 1000 * 60 * 5, // 5 minutes
  });
};

export const useStreamsSearch = (params = {}) => {
  return useQuery({
    queryKey: ['streams', 'search', params],
    queryFn: () => streamsApi.searchStreams(params),
    staleTime: 1000 * 60 * 5, // 5 minutes
    enabled: !!params.query || !!params.filters,
  });
};

export const useStream = (streamId, userId = null) => {
  return useQuery({
    queryKey: ['stream', streamId, userId],
    queryFn: () => streamsApi.getStream(streamId, userId),
    staleTime: 1000 * 60 * 5, // 5 minutes
    enabled: !!streamId,
  });
};

export const useUserStreams = (userId) => {
  return useQuery({
    queryKey: ['user', userId, 'streams'],
    queryFn: () => streamsApi.getUserStreams(userId),
    staleTime: 1000 * 60 * 5, // 5 minutes
    enabled: !!userId,
  });
};

export const useContinueWatching = (userId) => {
  return useQuery({
    queryKey: ['user', userId, 'continue-watching'],
    queryFn: () => streamsApi.getContinueWatching(userId),
    staleTime: 1000 * 60 * 5, // 5 minutes
    enabled: !!userId,
  });
};

export const useStreamsFeed = () => {
  const filters = useSelector(state => state.listingFilters);
  
  return useInfiniteQuery({
    queryKey: ['streams', 'feed', filters],
    queryFn: ({ pageParam = 1 }) => 
      streamsApi.getCatalog({
        page: pageParam,
        page_size: 20,
        filters: {
          stream_type: filters.categorySlug === 'live-matches' ? 4 : undefined, // 4 = Live
          genre: filters.category || undefined,
          sort_by: filters.sortBy || 'release_date',
        }
      }),
    getNextPageParam: (lastPage, pages) => {
      if (!lastPage.has_more) return undefined;
      return pages.length + 1;
    },
    staleTime: 1000 * 60 * 5, // 5 minutes
  });
};