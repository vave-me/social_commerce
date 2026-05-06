import { useQuery, useInfiniteQuery } from '@tanstack/react-query';
import { ticketsApi } from '@/api/client/ticketsApi';
import { useSelector } from 'react-redux';

export const useUpcomingMatches = (params = {}) => {
  return useQuery({
    queryKey: ['matches', 'upcoming', params],
    queryFn: () => ticketsApi.getUpcomingMatches(params),
    staleTime: 1000 * 60 * 5, // 5 minutes
  });
};

export const useMatchSearch = (params = {}) => {
  return useQuery({
    queryKey: ['matches', 'search', params],
    queryFn: () => ticketsApi.searchMatches(params),
    staleTime: 1000 * 60 * 5, // 5 minutes
    enabled: !!params.query || !!params.filters,
  });
};

export const useMatch = (matchId) => {
  return useQuery({
    queryKey: ['match', matchId],
    queryFn: () => ticketsApi.getMatch(matchId),
    staleTime: 1000 * 60 * 5, // 5 minutes
    enabled: !!matchId,
  });
};

export const useUserTickets = (userId, params = {}) => {
  return useQuery({
    queryKey: ['user', userId, 'tickets', params],
    queryFn: () => ticketsApi.getUserTickets(userId, params),
    staleTime: 1000 * 60 * 5, // 5 minutes
    enabled: !!userId,
  });
};

export const useMatchesFeed = () => {
  const filters = useSelector(state => state.listingFilters);
  
  return useInfiniteQuery({
    queryKey: ['matches', 'feed', filters],
    queryFn: ({ pageParam = 1 }) => 
      ticketsApi.getUpcomingMatches({
        page: pageParam,
        page_size: 20,
        competition_type: filters.categorySlug,
        days_ahead: 90,
      }),
    getNextPageParam: (lastPage, pages) => {
      if (lastPage.matches?.length < 20) return undefined;
      return pages.length + 1;
    },
    staleTime: 1000 * 60 * 5, // 5 minutes
  });
};