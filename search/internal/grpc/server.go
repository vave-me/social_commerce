// File: search/internal/grpc/server.go
package grpc

import (
	"context"
	"fmt"
	"log"
	"time"
	"middleman/internal/errorsotel"
	"middleman/search/internal/application"
	"middleman/search/internal/models"
	"middleman/search/searchpb"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type server struct {
	app application.Application
	searchpb.UnimplementedSearchServiceServer
}

func RegisterServer(
	ctx context.Context,
	app application.Application,
	registrar grpc.ServiceRegistrar,
) error {
	searchpb.RegisterSearchServiceServer(registrar, server{app: app})
	return nil
}

func handlePanic(span trace.Span, methodName string) {
	if r := recover(); r != nil {
		err := fmt.Errorf("panic recovered in %s: %v", methodName, r)
		if span != nil {
			span.RecordError(err, trace.WithStackTrace(true))
			span.SetStatus(codes.Error, "panic")
		}
		log.Printf("Panic recovered in %s: %v", methodName, r)
	}
}

// --- Order Methods ---

//func (s server) SearchOrders(ctx context.Context, req *searchpb.SearchOrdersRequest) (*searchpb.SearchOrdersResponse, error) {
//	span := trace.SpanFromContext(ctx)
//	defer handlePanic(span, "SearchOrders")
//
//	params := application.Search{ // Assumed application struct
//		UserCustomerID: req.GetUserCustomerId(),
//		After:          req.GetAfter().AsTime(),
//		Before:         req.GetBefore().AsTime(),
//		UserSellerIDs:  req.GetUserSellerIds(),
//		ProductIDs:     req.GetProductIds(),
//		MinTotal:       req.GetMinTotal(),
//		MaxTotal:       req.GetMaxTotal(),
//		Status:         req.GetStatus(),
//		Next:           req.GetNext(),
//		Limit:          req.GetLimit(),
//	}
//
//	orders, next, err := s.app.SearchOrders(ctx, params) // Assumed app method signature
//	if err != nil {
//		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
//		span.SetStatus(codes.Error, err.Error())
//		return nil, err
//	}
//
//	protoOrders := make([]*searchpb.Order, len(orders))
//	for i, order := range orders {
//		protoOrders[i] = s.orderFromDomain(order)
//	}
//
//	return &searchpb.SearchOrdersResponse{
//		Orders: protoOrders,
//		Next:   next,
//	}, nil
//}

func (s server) GetOrder(ctx context.Context, req *searchpb.GetOrderRequest) (*searchpb.GetOrderResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "GetOrder")

	span.SetAttributes(attribute.String("OrderID", req.GetId()))
	log.Printf("[SearchService] GetOrder: id=%s", req.GetId())

	order, err := s.app.GetOrder(ctx, application.GetOrder{
		OrderID: req.GetId(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	return &searchpb.GetOrderResponse{
		Order: s.orderFromDomain(order),
	}, nil
}

// --- User Methods ---

//func (s server) SearchUsers(ctx context.Context, req *searchpb.SearchUsersRequest) (*searchpb.SearchUsersResponse, error) {
//	span := trace.SpanFromContext(ctx)
//	defer handlePanic(span, "SearchUsers")
//
//	params := application.SearchUsers{ // Assumed application struct
//		Name: req.GetName(),
//	}
//
//	users, next, err := s.app.SearchUser(ctx, params) // Assumed app method signature
//	if err != nil {
//		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
//		span.SetStatus(codes.Error, err.Error())
//		return nil, err
//	}
//
//	protoUsers := make([]*searchpb.User, len(users))
//	for i, user := range users {
//		protoUsers[i] = s.userFromDomain(user)
//	}
//
//	return &searchpb.SearchUsersResponse{
//		Users: protoUsers,
//		Next:  next,
//	}, nil
//}

func (s server) GetUser(ctx context.Context, req *searchpb.GetUserRequest) (*searchpb.GetUserResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "GetUser")

	params := application.GetUser{ // Assumed application struct
		UserID: req.GetId(),
	}

	user, err := s.app.GetUser(ctx, params) // Assumed app method signature
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	return &searchpb.GetUserResponse{
		User: s.userFromDomain(user),
	}, nil
}

// --- Product Methods ---

func (s server) SearchProductsWithFilters(
	ctx context.Context,
	req *searchpb.SearchProductsWithFiltersRequest,
) (*searchpb.SearchProductsWithFiltersResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchProductsWithFilters")

	log.Printf("[SearchService] SearchProductsWithFilters: name=%s category=%s min=%d max=%d page=%d pageSize=%d",
		req.GetName(), req.GetCategoryId(), req.GetMinPrice(), req.GetMaxPrice(), req.GetPage(), req.GetPageSize())

	searchParams := application.SearchProductsWithFilters{
		Name:             req.GetName(),
		CategoryID:       req.GetCategoryId(),
		CategorySlug:     req.GetCategorySlug(),
		MinPrice:         req.GetMinPrice(),
		MaxPrice:         req.GetMaxPrice(),
		Brand:            req.GetBrand(),
		Condition:        req.GetCondition(),
		Model:            req.GetModel(),
		Tags:             req.GetTags(),
		ManageStock:      req.GetManageStock(),
		MinStock:         req.GetMinStock(),
		MaxStock:         req.GetMaxStock(),
		SKU:              req.GetSku(),
		Status:           req.GetStatus(),
		Negotiable:       req.GetNegotiable(),
		UserType:         req.GetUserType(),
		MiddlemanService: req.GetMiddlemanService(),
		HasVariants:      req.GetHasVariants(),
		ShippingCost:     req.GetShippingCost(),
		MinWeight:        req.GetMinWeight(),
		MaxWeight:        req.GetMaxWeight(),
		MinHeight:        req.GetMinHeight(),
		MaxHeight:        req.GetMaxHeight(),
		MinWidth:         req.GetMinWidth(),
		MaxWidth:         req.GetMaxWidth(),
		MinDepth:         req.GetMinDepth(),
		MaxDepth:         req.GetMaxDepth(),
		Offset:           req.GetOffset(),
		Limit:            req.GetLimit(),
		Lat:              float64(req.GetLat()),
		Lng:              float64(req.GetLng()),
		Radius:           int64(req.GetRadius()),
		Page:             req.GetPage(),
		PageSize:         req.GetPageSize(),
		SortBy:           req.GetSortBy(),
		SortOrder:        req.GetSortOrder(),
	}

	products, err := s.app.SearchProductsWithFilters(ctx, searchParams)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoProducts := make([]*searchpb.Product, len(products))
	for i, product := range products {
		protoProducts[i] = s.productFromDomain(product)
	}
	return &searchpb.SearchProductsWithFiltersResponse{
		Products:    protoProducts,
		CurrentPage: req.GetPage(),
	}, nil
}
func (s server) SearchProductsWithCategorySlug(
	ctx context.Context,
	req *searchpb.SearchProductsWithCategorySlugRequest,
) (*searchpb.SearchProductsWithCategorySlugResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchProductsWithCategorySlug")

	categorySlug := req.GetCategorySlug()
	offset := req.GetOffset()
	if offset < 0 {
		offset = 0
	}
	limit := req.GetLimit()
	if limit <= 0 {
		limit = 20
	}
	lat := req.GetLat()
	lng := req.GetLng()
	radius := req.GetRadius()
	if radius < 0 {
		radius = 0
	}
	page := req.GetPage()
	if page <= 0 {
		page = 1
	}
	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 20
	}
	sortBy := req.GetSortBy()
	sortOrder := req.GetSortOrder()
	if sortOrder == "" {
		sortOrder = "ASC"
	}

	searchParams := application.SearchProductsWithCategorySlug{
		CategorySlug: categorySlug,
		Offset:       offset,
		Limit:        limit,
		Lat:          float64(lat),
		Lng:          float64(lng),
		Radius:       int64(radius),
		Page:         page,
		PageSize:     pageSize,
		SortBy:       sortBy,
		SortOrder:    sortOrder,
	}

	products, err := s.app.SearchProductsWithCategorySlug(ctx, searchParams)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoProducts := make([]*searchpb.Product, len(products))
	for i, product := range products {
		protoProducts[i] = s.productFromDomain(product)
	}

	return &searchpb.SearchProductsWithCategorySlugResponse{
		Products:    protoProducts,
		CurrentPage: page,
	}, nil
}

func (s server) SearchProductsWithCategory(
	ctx context.Context,
	req *searchpb.SearchProductsWithCategoryRequest,
) (*searchpb.SearchProductsWithCategoryResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchProductsWithCategory")

	categoryID := req.GetCategoryId()
	offset := req.GetOffset()
	if offset < 0 {
		offset = 0
	}
	limit := req.GetLimit()
	if limit <= 0 {
		limit = 20
	}
	lat := req.GetLat()
	lng := req.GetLng()
	radius := req.GetRadius()
	if radius < 0 {
		radius = 0
	}
	page := req.GetPage()
	if page <= 0 {
		page = 1
	}
	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 20
	}
	sortBy := req.GetSortBy()
	sortOrder := req.GetSortOrder()
	if sortOrder == "" {
		sortOrder = "ASC"
	}

	searchParams := application.SearchProductsWithCategory{
		CategoryID: categoryID,
		Offset:     offset,
		Limit:      limit,
		Lat:        float64(lat),
		Lng:        float64(lng),
		Radius:     int64(radius),
		Page:       page,
		PageSize:   pageSize,
		SortBy:     sortBy,
		SortOrder:  sortOrder,
	}

	products, err := s.app.SearchProductsWithCategory(ctx, searchParams)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoProducts := make([]*searchpb.Product, len(products))
	for i, product := range products {
		protoProducts[i] = s.productFromDomain(product)
	}

	return &searchpb.SearchProductsWithCategoryResponse{
		Products:    protoProducts,
		CurrentPage: page,
	}, nil
}

func (s server) SearchProductsWithTerm(ctx context.Context, req *searchpb.SearchProductsWithTermRequest) (*searchpb.SearchProductsWithTermResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchProductsWithTerm")

	log.Printf("[SearchService] SearchProductsWithTerm: name=%s", req.GetName())

	products, err := s.app.SearchProductsWithTerm(ctx, application.SearchProductsWithTerm{
		Name: req.GetName(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoProducts := make([]*searchpb.Product, len(products))
	for i, product := range products {
		protoProducts[i] = s.productFromDomain(product)
	}
	return &searchpb.SearchProductsWithTermResponse{
		Products: protoProducts,
	}, nil
}
func (s server) GetProduct(ctx context.Context, req *searchpb.GetProductRequest) (*searchpb.GetProductResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "GetProduct")

	span.SetAttributes(attribute.String("ProductID", req.GetId()))
	log.Printf("[SearchService] GetProduct: id=%s", req.GetId())

	product, err := s.app.GetProduct(ctx, application.GetProduct{
		ProductID: req.GetId(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	return &searchpb.GetProductResponse{
		Product: s.productFromDomain(product),
	}, nil
}

func (s server) SuggestProducts(ctx context.Context, req *searchpb.SuggestProductsRequest) (*searchpb.SuggestProductsResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SuggestProducts")

	log.Printf("[SearchService] SuggestProducts: name=%s", req.GetName())

	suggestions, err := s.app.SuggestProducts(ctx, application.SuggestProducts{
		Name: req.GetName(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoProducts := make([]*searchpb.Product, len(suggestions))
	for i, product := range suggestions {
		protoProducts[i] = s.productFromDomain(product)
	}
	return &searchpb.SuggestProductsResponse{
		Suggestions: protoProducts,
	}, nil
}

// --- Post Methods ---

func (s server) SearchPostsWithFilters(
	ctx context.Context,
	req *searchpb.SearchPostsWithFiltersRequest,
) (*searchpb.SearchPostsWithFiltersResponse, error) {

	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchPostsWithFilters")

	log.Printf("[SearchService] SearchPostsWithFilters: name=%s page=%d page_size=%d",
		req.GetName(), req.GetPage(), req.GetPageSize())

	searchParams := application.SearchPostsWithFilters{
		Name:         req.GetName(),
		Description:  req.GetDescription(),
		PostType:     req.GetPostType(),
		UserType:     req.GetUserType(),
		CategoryID:   req.GetCategoryId(),
		CategorySlug: req.GetCategorySlug(),
		Tags:         req.GetTags(),
		Status:       req.GetStatus(),
		Thumbnail:    req.GetThumbnail(),
		Lat:          float64(req.GetLat()),
		Lng:          float64(req.GetLng()),
		Radius:       int64(req.GetRadius()),
		Page:         req.GetPage(),
		PageSize:     req.GetPageSize(),
		SortBy:       req.GetSortBy(),
		SortOrder:    req.GetSortOrder(),
	}

	posts, err := s.app.SearchPostsWithFilters(ctx, searchParams)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoPosts := make([]*searchpb.Post, len(posts))
	for i, p := range posts {
		protoPosts[i] = s.postFromDomain(p)
	}

	return &searchpb.SearchPostsWithFiltersResponse{
		Posts:       protoPosts,
		CurrentPage: req.GetPage(),
	}, nil
}

func (s server) SearchPostsWithTerm(
	ctx context.Context,
	req *searchpb.SearchPostsWithTermRequest,
) (*searchpb.SearchPostsWithTermResponse, error) {

	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchPostsWithTerm")

	log.Printf("[SearchService] SearchPostsWithTerm: name=%s", req.GetName())

	posts, err := s.app.SearchPostsWithTerm(ctx, application.SearchPostsWithTerm{
		Name: req.GetName(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoPosts := make([]*searchpb.Post, len(posts))
	for i, p := range posts {
		protoPosts[i] = s.postFromDomain(p)
	}

	return &searchpb.SearchPostsWithTermResponse{
		Posts: protoPosts,
	}, nil
}

func (s server) SuggestPosts(
	ctx context.Context,
	req *searchpb.SuggestPostsRequest,
) (*searchpb.SuggestPostsResponse, error) {

	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SuggestPosts")

	log.Printf("[SearchService] SuggestPosts: name=%s", req.GetName())

	suggestions, err := s.app.SuggestPosts(ctx, application.SuggestPosts{
		Name: req.GetName(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoPosts := make([]*searchpb.Post, len(suggestions))
	for i, p := range suggestions {
		protoPosts[i] = s.postFromDomain(p)
	}
	return &searchpb.SuggestPostsResponse{
		Suggestions: protoPosts,
	}, nil
}

func (s server) GetPost(
	ctx context.Context,
	req *searchpb.GetPostRequest,
) (*searchpb.GetPostResponse, error) {

	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "GetPost")

	span.SetAttributes(attribute.String("PostID", req.GetId()))
	log.Printf("[SearchService] GetPost: id=%s", req.GetId())

	post, err := s.app.GetPost(ctx, application.GetPost{
		PostID: req.GetId(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	return &searchpb.GetPostResponse{
		Post: s.postFromDomain(post),
	}, nil
}

func (s server) SearchPostsWithCategorySlug(
	ctx context.Context,
	req *searchpb.SearchPostsWithCategorySlugRequest,
) (*searchpb.SearchPostsWithCategorySlugResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchPostsWithCategorySlug")
	// Assumed Implementation:
	categorySlug := req.GetCategorySlug()
	offset := req.GetOffset()
	if offset < 0 {
		offset = 0
	}
	limit := req.GetLimit()
	if limit <= 0 {
		limit = 20
	}
	lat := req.GetLat()
	lng := req.GetLng()
	radius := req.GetRadius()
	if radius < 0 {
		radius = 0
	}
	page := req.GetPage()
	if page <= 0 {
		page = 1
	}
	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 20
	}
	sortBy := req.GetSortBy()
	sortOrder := req.GetSortOrder()
	if sortOrder == "" {
		sortOrder = "ASC"
	}

	params := application.SearchPostsWithCategorySlug{ // Assumed struct
		CategorySlug: categorySlug,
		Offset:       offset,
		Limit:        limit,
		Lat:          float64(lat),
		Lng:          float64(lng),
		Radius:       int64(radius),
		Page:         page,
		PageSize:     pageSize,
		SortBy:       sortBy,
		SortOrder:    sortOrder,
	}
	posts, err := s.app.SearchPostsWithCategorySlug(ctx, params) // Assumed method
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	protoPosts := make([]*searchpb.Post, len(posts))
	for i, p := range posts {
		protoPosts[i] = s.postFromDomain(p)
	}
	return &searchpb.SearchPostsWithCategorySlugResponse{Posts: protoPosts, CurrentPage: page}, nil
}

func (s server) SearchPostsWithCategory(
	ctx context.Context,
	req *searchpb.SearchPostsWithCategoryRequest,
) (*searchpb.SearchPostsWithCategoryResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchPostsWithCategory")
	// Assumed Implementation:
	categoryID := req.GetCategoryId()
	offset := req.GetOffset()
	if offset < 0 {
		offset = 0
	}
	limit := req.GetLimit()
	if limit <= 0 {
		limit = 20
	}
	lat := req.GetLat()
	lng := req.GetLng()
	radius := req.GetRadius()
	if radius < 0 {
		radius = 0
	}
	page := req.GetPage()
	if page <= 0 {
		page = 1
	}
	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 20
	}
	sortBy := req.GetSortBy()
	sortOrder := req.GetSortOrder()
	if sortOrder == "" {
		sortOrder = "ASC"
	}

	params := application.SearchPostsWithCategory{ // Assumed struct
		CategoryID: categoryID,
		Offset:     offset,
		Limit:      limit,
		Lat:        float64(lat),
		Lng:        float64(lng),
		Radius:     int64(radius),
		Page:       page,
		PageSize:   pageSize,
		SortBy:     sortBy,
		SortOrder:  sortOrder,
	}
	posts, err := s.app.SearchPostsWithCategory(ctx, params) // Assumed method
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	protoPosts := make([]*searchpb.Post, len(posts))
	for i, p := range posts {
		protoPosts[i] = s.postFromDomain(p)
	}
	return &searchpb.SearchPostsWithCategoryResponse{Posts: protoPosts, CurrentPage: page}, nil
}

// --- Ticket Methods ---

func (s server) GetTicket(ctx context.Context, req *searchpb.GetTicketRequest) (*searchpb.GetTicketResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "GetTicket")

	span.SetAttributes(attribute.String("TicketID", req.GetId()))
	log.Printf("[SearchService] GetTicket: id=%s", req.GetId())

	ticket, err := s.app.GetTicket(ctx, application.GetTicket{
		TicketID: req.GetId(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	return &searchpb.GetTicketResponse{
		Ticket: s.ticketFromDomain(ticket),
	}, nil
}

func (s server) SearchTicketsWithFilters(ctx context.Context, req *searchpb.SearchTicketsWithFiltersRequest) (*searchpb.SearchTicketsWithFiltersResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchTicketsWithFilters")

	log.Printf("[SearchService] SearchTicketsWithFilters: matchID=%s teamID=%s page=%d pageSize=%d",
		req.GetMatchId(), req.GetHomeTeamId(), req.GetPage(), req.GetPageSize())

	searchParams := application.SearchTicketsWithFilters{
		MatchID:         req.GetMatchId(),
		HomeTeamID:      req.GetHomeTeamId(),
		AwayTeamID:      req.GetAwayTeamId(),
		StadiumID:       req.GetStadiumId(),
		CompetitionType: req.GetCompetitionType(),
		MatchStatus:     req.GetMatchStatus(),
		TicketStatus:    req.GetTicketStatus(),
		OwnerID:         "",
		MinPrice:        req.GetMinPrice(),
		MaxPrice:        req.GetMaxPrice(),
		MatchDateFrom:   time.Time{},
		MatchDateTo:     time.Time{},
		SectorType:      req.GetSectorType(),
		OnlyAvailable:   req.GetOnlyAvailable(),
		OnlyResellable:  req.GetOnlyResellable(),
		SearchText:      req.GetSearchText(),
		Page:            req.GetPage(),
		PageSize:        req.GetPageSize(),
		SortBy:          req.GetSortBy(),
		SortOrder:       req.GetSortOrder(),
		Lat:             float64(req.GetLat()),
		Lng:             float64(req.GetLng()),
		Radius:          req.GetRadius(),
	}
	
	// Safely handle timestamps
	if from := req.GetMatchDateFrom(); from != nil {
		searchParams.MatchDateFrom = from.AsTime()
	}
	if to := req.GetMatchDateTo(); to != nil {
		searchParams.MatchDateTo = to.AsTime()
	}

	tickets, total, err := s.app.SearchTicketsWithFilters(ctx, searchParams)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoTickets := make([]*searchpb.Ticket, len(tickets))
	for i, ticket := range tickets {
		protoTickets[i] = s.ticketFromDomain(ticket)
	}
	return &searchpb.SearchTicketsWithFiltersResponse{
		Tickets:     protoTickets,
		TotalCount:  total,
		CurrentPage: req.GetPage(),
	}, nil
}

func (s server) SearchTicketsWithTerm(ctx context.Context, req *searchpb.SearchTicketsWithTermRequest) (*searchpb.SearchTicketsWithTermResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchTicketsWithTerm")

	log.Printf("[SearchService] SearchTicketsWithTerm: term=%s", req.GetSearchTerm())

	tickets, err := s.app.SearchTicketsWithTerm(ctx, application.SearchTicketsWithTerm{
		SearchTerm: req.GetSearchTerm(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoTickets := make([]*searchpb.Ticket, len(tickets))
	for i, ticket := range tickets {
		protoTickets[i] = s.ticketFromDomain(ticket)
	}
	return &searchpb.SearchTicketsWithTermResponse{
		Tickets: protoTickets,
	}, nil
}

func (s server) SearchUpcomingMatches(ctx context.Context, req *searchpb.SearchUpcomingMatchesRequest) (*searchpb.SearchUpcomingMatchesResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchUpcomingMatches")

	log.Printf("[SearchService] SearchUpcomingMatches: teamID=%s stadiumID=%s daysAhead=%d",
		req.GetTeamId(), req.GetStadiumId(), req.GetDaysAhead())

	tickets, total, err := s.app.SearchUpcomingMatches(ctx, application.SearchUpcomingMatches{
		TeamID:          req.GetTeamId(),
		StadiumID:       req.GetStadiumId(),
		CompetitionType: req.GetCompetitionType(),
		DaysAhead:       int(req.GetDaysAhead()),
		Page:            req.GetPage(),
		PageSize:        req.GetPageSize(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoTickets := make([]*searchpb.Ticket, len(tickets))
	for i, ticket := range tickets {
		protoTickets[i] = s.ticketFromDomain(ticket)
	}
	return &searchpb.SearchUpcomingMatchesResponse{
		Tickets:    protoTickets,
		TotalCount: total,
	}, nil
}

func (s server) SearchTicketsByTeam(ctx context.Context, req *searchpb.SearchTicketsByTeamRequest) (*searchpb.SearchTicketsByTeamResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchTicketsByTeam")

	log.Printf("[SearchService] SearchTicketsByTeam: teamID=%s", req.GetTeamId())

	tickets, err := s.app.SearchTicketsByTeam(ctx, application.SearchTicketsByTeam{
		TeamID: req.GetTeamId(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoTickets := make([]*searchpb.Ticket, len(tickets))
	for i, ticket := range tickets {
		protoTickets[i] = s.ticketFromDomain(ticket)
	}
	return &searchpb.SearchTicketsByTeamResponse{
		Tickets: protoTickets,
	}, nil
}

// --- Stream Methods ---

func (s server) GetStream(ctx context.Context, req *searchpb.GetStreamRequest) (*searchpb.GetStreamResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "GetStream")

	span.SetAttributes(attribute.String("StreamID", req.GetId()))
	log.Printf("[SearchService] GetStream: id=%s", req.GetId())

	stream, err := s.app.GetStream(ctx, application.GetStream{
		StreamID: req.GetId(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	return &searchpb.GetStreamResponse{
		Stream: s.streamFromDomain(stream),
	}, nil
}

func (s server) SearchStreamsWithFilters(ctx context.Context, req *searchpb.SearchStreamsWithFiltersRequest) (*searchpb.SearchStreamsWithFiltersResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchStreamsWithFilters")

	log.Printf("[SearchService] SearchStreamsWithFilters: title=%s type=%s page=%d pageSize=%d",
		req.GetTitle(), req.GetStreamType(), req.GetPage(), req.GetPageSize())

	searchParams := application.SearchStreamsWithFilters{
		Title:          req.GetTitle(),
		StreamType:     req.GetStreamType(),
		ContentRating:  req.GetContentRating(),
		AccessType:     req.GetAccessType(),
		Genre:          req.GetGenre(),
		Language:       req.GetLanguage(),
		Country:        req.GetCountry(),
		Studio:         req.GetStudio(),
		MinDuration:    req.GetMinDuration(),
		MaxDuration:    req.GetMaxDuration(),
		MinRating:      float64(req.GetMinRating()),
		ReleasedAfter:  time.Time{},
		ReleasedBefore: time.Time{},
		SearchText:     req.GetSearchText(),
		Page:           req.GetPage(),
		PageSize:       req.GetPageSize(),
		SortBy:         req.GetSortBy(),
		SortOrder:      req.GetSortOrder(),
	}
	
	// Safely handle timestamps
	if after := req.GetReleasedAfter(); after != nil {
		searchParams.ReleasedAfter = after.AsTime()
	}
	if before := req.GetReleasedBefore(); before != nil {
		searchParams.ReleasedBefore = before.AsTime()
	}

	streams, total, err := s.app.SearchStreamsWithFilters(ctx, searchParams)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoStreams := make([]*searchpb.Stream, len(streams))
	for i, stream := range streams {
		protoStreams[i] = s.streamFromDomain(stream)
	}
	return &searchpb.SearchStreamsWithFiltersResponse{
		Streams:     protoStreams,
		TotalCount:  total,
		CurrentPage: req.GetPage(),
	}, nil
}

func (s server) SearchStreamsWithTerm(ctx context.Context, req *searchpb.SearchStreamsWithTermRequest) (*searchpb.SearchStreamsWithTermResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchStreamsWithTerm")

	log.Printf("[SearchService] SearchStreamsWithTerm: term=%s", req.GetSearchTerm())

	streams, err := s.app.SearchStreamsWithTerm(ctx, application.SearchStreamsWithTerm{
		SearchTerm: req.GetSearchTerm(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoStreams := make([]*searchpb.Stream, len(streams))
	for i, stream := range streams {
		protoStreams[i] = s.streamFromDomain(stream)
	}
	return &searchpb.SearchStreamsWithTermResponse{
		Streams: protoStreams,
	}, nil
}

func (s server) SearchStreamsByGenre(ctx context.Context, req *searchpb.SearchStreamsByGenreRequest) (*searchpb.SearchStreamsByGenreResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchStreamsByGenre")

	log.Printf("[SearchService] SearchStreamsByGenre: genre=%s", req.GetGenre())

	streams, total, err := s.app.SearchStreamsByGenre(ctx, application.SearchStreamsByGenre{
		Genre:     req.GetGenre(),
		Page:      req.GetPage(),
		PageSize:  req.GetPageSize(),
		SortBy:    req.GetSortBy(),
		SortOrder: req.GetSortOrder(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoStreams := make([]*searchpb.Stream, len(streams))
	for i, stream := range streams {
		protoStreams[i] = s.streamFromDomain(stream)
	}
	return &searchpb.SearchStreamsByGenreResponse{
		Streams:    protoStreams,
		TotalCount: total,
	}, nil
}

func (s server) SearchStreamsByType(ctx context.Context, req *searchpb.SearchStreamsByTypeRequest) (*searchpb.SearchStreamsByTypeResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "SearchStreamsByType")

	log.Printf("[SearchService] SearchStreamsByType: type=%s", req.GetStreamType())

	streams, total, err := s.app.SearchStreamsByType(ctx, application.SearchStreamsByType{
		StreamType: req.GetStreamType(),
		Page:       req.GetPage(),
		PageSize:   req.GetPageSize(),
		SortBy:     req.GetSortBy(),
		SortOrder:  req.GetSortOrder(),
	})
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	protoStreams := make([]*searchpb.Stream, len(streams))
	for i, stream := range streams {
		protoStreams[i] = s.streamFromDomain(stream)
	}
	return &searchpb.SearchStreamsByTypeResponse{
		Streams:    protoStreams,
		TotalCount: total,
	}, nil
}

func (s server) UnifiedSearch(ctx context.Context, req *searchpb.UnifiedSearchRequest) (*searchpb.UnifiedSearchResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "UnifiedSearch")

	log.Printf("[SearchService] UnifiedSearch: term=%s entityTypes=%v page=%d pageSize=%d",
		req.GetSearchTerm(), req.GetEntityTypes(), req.GetPage(), req.GetPageSize())

	params := application.UnifiedSearchParams{
		SearchTerm:       req.GetSearchTerm(),
		EntityTypes:      req.GetEntityTypes(),
		Page:             req.GetPage(),
		PageSize:         req.GetPageSize(),
		Lat:              float64(req.GetLat()),
		Lng:              float64(req.GetLng()),
		Radius:           req.GetRadius(),
		SortBy:           req.GetSortBy(),
		SortOrder:        req.GetSortOrder(),
		MinPrice:         req.GetMinPrice(),
		MaxPrice:         req.GetMaxPrice(),
		CategoryID:       req.GetCategoryId(),
		CategorySlug:     req.GetCategorySlug(),
		UserType:         req.GetUserType(),
		Negotiable:       req.GetNegotiable(),
		Brand:            req.GetBrand(),
		Condition:        req.GetCondition(),
		Model:            req.GetModel(),
		Tags:             req.GetTags(),
		HasVariants:      req.GetHasVariants(),
		MiddlemanService: req.GetMiddlemanService(),
		Status:           req.GetStatus(),
		ServiceType:      req.GetServiceType(),
	}

	results, err := s.app.UnifiedSearch(ctx, params)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	// Calculate pagination metadata
	totalPages := int64(0)
	if results.PageSize > 0 {
		totalPages = (results.TotalCount + results.PageSize - 1) / results.PageSize
	}
	hasMore := results.Page < totalPages

	// Generate next cursor (could be enhanced with timestamp/ID for stable pagination)
	nextCursor := ""
	if hasMore {
		nextCursor = fmt.Sprintf("page:%d", results.Page+1)
	}

	response := &searchpb.UnifiedSearchResponse{
		Results:      make([]*searchpb.UnifiedSearchResult, len(results.Results)),
		TotalCount:   results.TotalCount,
		Page:         results.Page,
		PageSize:     results.PageSize,
		CountsByType: results.CountsByType,
		HasMore:      hasMore,
		TotalPages:   totalPages,
		NextCursor:   nextCursor,
	}

	for i, result := range results.Results {
		response.Results[i] = s.unifiedResultFromDomain(result)
	}

	return response, nil
}

func (s server) UnifiedFeed(ctx context.Context, req *searchpb.UnifiedFeedRequest) (*searchpb.UnifiedFeedResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "UnifiedFeed")

	// Apply default pagination
	page := req.GetPage()
	pageSize := req.GetPageSize()

	// Ensure reasonable defaults
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20 // Default page size
	}

	log.Printf("[SearchService] UnifiedFeed: feed_type=%s entityTypes=%v page=%d pageSize=%d",
		req.GetFeedType(), req.GetEntityTypes(), page, pageSize)

	params := application.UnifiedFeedParams{
		EntityTypes: req.GetEntityTypes(),
		FeedType:    req.GetFeedType(),
		Page:        page,
		PageSize:    pageSize,
		Lat:         float64(req.GetLat()),
		Lng:         float64(req.GetLng()),
		Radius:      req.GetRadius(),
		UserID:      req.GetUserId(),
	}

	results, err := s.app.UnifiedFeed(ctx, params)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	// Calculate pagination metadata
	totalPages := int64(0)
	if pageSize > 0 && results.TotalCount > 0 {
		totalPages = (results.TotalCount + pageSize - 1) / pageSize
	}
	hasMore := page < totalPages

	// Generate next cursor
	nextCursor := ""
	if hasMore {
		nextCursor = fmt.Sprintf("page:%d", page+1)
	}

	// Create response with pagination metadata
	response := &searchpb.UnifiedFeedResponse{
		Items:       make([]*searchpb.UnifiedSearchResult, len(results.Items)),
		HasMore:     hasMore,
		TotalCount:  results.TotalCount,
		CurrentPage: page,
		TotalPages:  totalPages,
		NextCursor:  nextCursor,
	}

	for i, item := range results.Items {
		response.Items[i] = s.unifiedResultFromDomain(item)
	}

	return response, nil
}

func (s server) GetCatalog(ctx context.Context, req *searchpb.GetCatalogRequest) (*searchpb.UnifiedFeedResponse, error) {
	span := trace.SpanFromContext(ctx)
	defer handlePanic(span, "UnifiedFeed")

	// Apply default pagination
	page := req.GetPage()
	pageSize := req.GetPageSize()

	// Ensure reasonable defaults
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20 // Default page size
	}

	log.Printf("[SearchService] UnifiedFeed: feed_type=%s entityTypes=%v page=%d pageSize=%d",
		req.GetFeedType(), req.GetEntityTypes(), page, pageSize)

	params := application.UnifiedFeedParams{
		EntityTypes: req.GetEntityTypes(),
		FeedType:    req.GetFeedType(),
		Page:        page,
		PageSize:    pageSize,
		Lat:         float64(req.GetLat()),
		Lng:         float64(req.GetLng()),
		Radius:      req.GetRadius(),
		UserID:      req.GetUserId(),
	}

	results, err := s.app.UnifiedFeed(ctx, params)
	if err != nil {
		span.RecordError(err, trace.WithAttributes(errorsotel.ErrAttrs(err)...))
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	// Calculate pagination metadata
	totalPages := int64(0)
	if pageSize > 0 && results.TotalCount > 0 {
		totalPages = (results.TotalCount + pageSize - 1) / pageSize
	}
	hasMore := page < totalPages

	// Generate next cursor
	nextCursor := ""
	if hasMore {
		nextCursor = fmt.Sprintf("page:%d", page+1)
	}

	// Create response with pagination metadata
	response := &searchpb.UnifiedFeedResponse{
		Items:       make([]*searchpb.UnifiedSearchResult, len(results.Items)),
		HasMore:     hasMore,
		TotalCount:  results.TotalCount,
		CurrentPage: page,
		TotalPages:  totalPages,
		NextCursor:  nextCursor,
	}

	for i, item := range results.Items {
		response.Items[i] = s.unifiedResultFromDomain(item)
	}

	return response, nil
}

// unifiedResultFromDomain converts the domain model of UnifiedSearchResult to the protobuf version
func (s server) unifiedResultFromDomain(result application.UnifiedSearchResult) *searchpb.UnifiedSearchResult {
	pbResult := &searchpb.UnifiedSearchResult{
		EntityType:     result.EntityType,
		RelevanceScore: float32(result.RelevanceScore),
	}

	if result.CreatedAt.IsZero() == false {
		pbResult.CreatedAt = timestamppb.New(result.CreatedAt)
	}
	if result.UpdatedAt.IsZero() == false {
		pbResult.UpdatedAt = timestamppb.New(result.UpdatedAt)
	}

	// Set the appropriate entity based on the entity type
	switch result.EntityType {
	case "product":
		if result.Product != nil {
			pbResult.Item = &searchpb.UnifiedSearchResult_Product{
				Product: s.productFromDomain(result.Product),
			}
		}
	case "ticket":
		if result.Ticket != nil {
			pbResult.Item = &searchpb.UnifiedSearchResult_Ticket{
				Ticket: s.ticketFromDomain(result.Ticket),
			}
		}
	case "stream":
		if result.Stream != nil {
			pbResult.Item = &searchpb.UnifiedSearchResult_Stream{
				Stream: s.streamFromDomain(result.Stream),
			}
		}
	case "post":
		if result.Post != nil {
			pbResult.Item = &searchpb.UnifiedSearchResult_Post{
				Post: s.postFromDomain(result.Post),
			}
		}
	}

	return pbResult
}

// --- Helper Functions ---

func (s server) orderFromDomain(order *models.Order) *searchpb.Order {
	if order == nil {
		return nil
	}
	protoItems := make([]*searchpb.Order_Item, len(order.Items))
	for i, it := range order.Items {
		protoItems[i] = &searchpb.Order_Item{
			ProductId:      it.ProductID,
			UserSellerId:   it.UserSellerID,
			ProductName:    it.ProductName,
			UserSellerName: it.UserSellerName,
			Price:          it.Price,
			Quantity:       it.Quantity,
		}
	}
	return &searchpb.Order{
		OrderId:          order.OrderID,
		UserCustomerId:   order.UserCustomerID,
		UserCustomerName: order.UserCustomerName,
		Total:            order.Total,
		Status:           order.Status,
		Items:            protoItems,
	}
}

func (s server) productFromDomain(product *models.Product) *searchpb.Product {
	if product == nil {
		return nil
	}
	pbAttrs := make([]*searchpb.Attribute, len(product.Attributes))
	for i, a := range product.Attributes {
		pbAttrs[i] = &searchpb.Attribute{Key: a.Key, Value: a.Value}
	}
	pbOpts := make([]*searchpb.Option, len(product.Options))
	for i, o := range product.Options {
		pbOpts[i] = &searchpb.Option{Name: o.Name, Value: o.Value, Price: int64(o.Price)}
	}

	// Create ItemMetric protobuf if it exists
	var pbMetrics *searchpb.ItemMetric
	if product.Metrics != nil {
		pbMetrics = &searchpb.ItemMetric{
			Id:                   product.Metrics.ID,
			EntityType:           product.Metrics.EntityType,
			LikesCount:           product.Metrics.LikesCount,
			DislikesCount:        product.Metrics.DislikesCount,
			CommentsCount:        product.Metrics.CommentsCount,
			SharedCount:          product.Metrics.SharedCount,
			AddedToWishlistCount: product.Metrics.AddedToWishlistCount,
			AddedToBasketCount:   product.Metrics.AddedToBasketCount,
			VisitedCount:         product.Metrics.VisitedCount,
			ReportedCount:        product.Metrics.ReportedCount,
			FollowerCount:        product.Metrics.FollowerCount,
			ReviewsCount:         product.Metrics.ReviewsCount,
			RatingCount:          product.Metrics.RatingCount,
			VideosCount:          product.Metrics.VideosCount,
			ImagesCount:          product.Metrics.ImagesCount,
			Rating:               product.Metrics.Rating,
			Category:             product.Metrics.Category,
			CategoryId:           product.Metrics.CategoryID,
			CategorySlug:         product.Metrics.CategorySlug,
		}
	}

	return &searchpb.Product{
		Id:               product.ProductID,
		Name:             product.Name,
		Description:      product.Description,
		BasePrice:        product.BasePrice,
		UserSellerId:     product.UserSellerID,
		CategoryId:       product.CategoryID,
		CategorySlug:     product.CategorySlug,
		Brand:            product.Brand,
		Condition:        product.Condition,
		Model:            product.Model,
		Tags:             product.Tags,
		ManageStocks:     product.ManageStock,
		Stock:            product.Stock,
		Sku:              product.SKU,
		Attributes:       pbAttrs,
		Weight:           product.Weight,
		Height:           product.Height,
		Width:            product.Width,
		Depth:            product.Depth,
		Status:           product.Status,
		Negotiable:       product.Negotiable,
		MiddlemanService: product.MiddlemanService,
		UserType:         product.UserType,
		ShippingCost:     product.ShippingCost,
		HasVariants:      product.HasVariants,
		Options:          pbOpts,
		Lat:              float32(product.Lat),
		Lng:              float32(product.Lng),
		Thumbnail:        product.Thumbnail,
		EntityType:       "product",
		Metrics:          pbMetrics,
		CreatedAt:        timestamppb.New(product.CreatedAt),
		UpdatedAt:        timestamppb.New(product.UpdatedAt),
	}
}

func (s server) postFromDomain(post *models.Post) *searchpb.Post {
	if post == nil {
		return nil
	}

	// Create ItemMetric protobuf if it exists
	var pbMetrics *searchpb.ItemMetric
	if post.Metrics != nil {
		pbMetrics = &searchpb.ItemMetric{
			Id:                   post.Metrics.ID,
			EntityType:           post.Metrics.EntityType,
			LikesCount:           post.Metrics.LikesCount,
			DislikesCount:        post.Metrics.DislikesCount,
			CommentsCount:        post.Metrics.CommentsCount,
			SharedCount:          post.Metrics.SharedCount,
			AddedToWishlistCount: post.Metrics.AddedToWishlistCount,
			AddedToBasketCount:   post.Metrics.AddedToBasketCount,
			VisitedCount:         post.Metrics.VisitedCount,
			ReportedCount:        post.Metrics.ReportedCount,
			FollowerCount:        post.Metrics.FollowerCount,
			ReviewsCount:         post.Metrics.ReviewsCount,
			RatingCount:          post.Metrics.RatingCount,
			VideosCount:          post.Metrics.VideosCount,
			ImagesCount:          post.Metrics.ImagesCount,
			Rating:               post.Metrics.Rating,
			Category:             post.Metrics.Category,
			CategoryId:           post.Metrics.CategoryID,
			CategorySlug:         post.Metrics.CategorySlug,
		}
	}

	return &searchpb.Post{
		Id:           post.PostID,
		UserId:       post.UserID,
		Name:         post.Name,
		Description:  post.Description,
		TypeOfPost:   post.TypeOfPost,
		UserType:     post.UserType,
		CategoryId:   post.CategoryID,
		CategorySlug: post.CategorySlug,
		Tags:         post.Tags,
		Status:       post.Status,
		Thumbnail:    post.Thumbnail,
		Lat:          float32(post.Lat),
		Lng:          float32(post.Lng),
		EntityType:   "post",
		Metrics:      pbMetrics,
		CreatedAt:    timestamppb.New(post.CreatedAt),
		UpdatedAt:    timestamppb.New(post.UpdatedAt),
	}
}
func (s server) ticketFromDomain(ticket *models.Ticket) *searchpb.Ticket {
	if ticket == nil {
		return nil
	}

	// Create ItemMetric protobuf if it exists
	var pbMetrics *searchpb.ItemMetric
	if ticket.Metrics != nil {
		pbMetrics = &searchpb.ItemMetric{
			Id:                   ticket.Metrics.ID,
			EntityType:           ticket.Metrics.EntityType,
			LikesCount:           ticket.Metrics.LikesCount,
			DislikesCount:        ticket.Metrics.DislikesCount,
			CommentsCount:        ticket.Metrics.CommentsCount,
			SharedCount:          ticket.Metrics.SharedCount,
			AddedToWishlistCount: ticket.Metrics.AddedToWishlistCount,
			AddedToBasketCount:   ticket.Metrics.AddedToBasketCount,
			VisitedCount:         ticket.Metrics.VisitedCount,
			ReportedCount:        ticket.Metrics.ReportedCount,
			FollowerCount:        ticket.Metrics.FollowerCount,
			ReviewsCount:         ticket.Metrics.ReviewsCount,
			RatingCount:          ticket.Metrics.RatingCount,
			VideosCount:          ticket.Metrics.VideosCount,
			ImagesCount:          ticket.Metrics.ImagesCount,
			Rating:               ticket.Metrics.Rating,
			Category:             ticket.Metrics.Category,
			CategoryId:           ticket.Metrics.CategoryID,
			CategorySlug:         ticket.Metrics.CategorySlug,
		}
	}

	pbTicket := &searchpb.Ticket{
		Id:              ticket.ID,
		MatchId:         ticket.MatchID,
		HomeTeamId:      ticket.HomeTeamID,
		HomeTeamName:    ticket.HomeTeamName,
		AwayTeamId:      ticket.AwayTeamID,
		AwayTeamName:    ticket.AwayTeamName,
		StadiumId:       ticket.StadiumID,
		StadiumName:     ticket.StadiumName,
		StadiumCity:     ticket.StadiumCity,
		SectorId:        ticket.SectorID,
		SectorName:      ticket.SectorName,
		SectorType:      ticket.SectorType,
		RowNumber:       ticket.RowNumber,
		SeatNumber:      ticket.SeatNumber,
		MatchDate:       timestamppb.New(ticket.MatchDate),
		MatchStatus:     ticket.MatchStatus,
		TicketStatus:    ticket.TicketStatus,
		CompetitionType: ticket.CompetitionType,
		CompetitionName: ticket.CompetitionName,
		Round:           ticket.Round,
		Season:          ticket.Season,
		Price:           ticket.Price,
		OriginalPrice:   ticket.OriginalPrice,
		OwnerId:         ticket.OwnerID,
		OwnerName:       ticket.OwnerName,
		IsTransferable:  ticket.IsTransferable,
		IsResellable:    ticket.IsResellable,
		Tags:            ticket.Tags,
		Thumbnail:       ticket.Thumbnail,
		Lat:             float32(ticket.Lat),
		Lng:             float32(ticket.Lng),
		EntityType:      "ticket",
		Metrics:         pbMetrics,
		CreatedAt:       timestamppb.New(ticket.CreatedAt),
		UpdatedAt:       timestamppb.New(ticket.UpdatedAt),
	}

	// Add optional timestamps
	if ticket.ValidatedAt != nil {
		pbTicket.ValidatedAt = timestamppb.New(*ticket.ValidatedAt)
	}
	if ticket.PurchasedAt != nil {
		pbTicket.PurchasedAt = timestamppb.New(*ticket.PurchasedAt)
	}
	if ticket.ExpiresAt != nil {
		pbTicket.ExpiresAt = timestamppb.New(*ticket.ExpiresAt)
	}

	return pbTicket
}

func (s server) streamFromDomain(stream *models.Stream) *searchpb.Stream {
	if stream == nil {
		return nil
	}

	// Create ItemMetric protobuf if it exists
	var pbMetrics *searchpb.ItemMetric
	if stream.Metrics != nil {
		pbMetrics = &searchpb.ItemMetric{
			Id:                   stream.Metrics.ID,
			EntityType:           stream.Metrics.EntityType,
			LikesCount:           stream.Metrics.LikesCount,
			DislikesCount:        stream.Metrics.DislikesCount,
			CommentsCount:        stream.Metrics.CommentsCount,
			SharedCount:          stream.Metrics.SharedCount,
			AddedToWishlistCount: stream.Metrics.AddedToWishlistCount,
			AddedToBasketCount:   stream.Metrics.AddedToBasketCount,
			VisitedCount:         stream.Metrics.VisitedCount,
			ReportedCount:        stream.Metrics.ReportedCount,
			FollowerCount:        stream.Metrics.FollowerCount,
			ReviewsCount:         stream.Metrics.ReviewsCount,
			RatingCount:          stream.Metrics.RatingCount,
			VideosCount:          stream.Metrics.VideosCount,
			ImagesCount:          stream.Metrics.ImagesCount,
			Rating:               stream.Metrics.Rating,
			Category:             stream.Metrics.Category,
			CategoryId:           stream.Metrics.CategoryID,
			CategorySlug:         stream.Metrics.CategorySlug,
		}
	}

	pbStream := &searchpb.Stream{
		Id:                 stream.ID,
		Title:              stream.Title,
		Description:        stream.Description,
		Synopsis:           stream.Synopsis,
		StreamType:         stream.StreamType,
		StreamStatus:       stream.StreamStatus,
		StreamUrl:          stream.StreamURL,
		ThumbnailUrl:       stream.ThumbnailURL,
		TrailerUrl:         stream.TrailerURL,
		Duration:           stream.Duration,
		ContentRating:      stream.ContentRating,
		AccessType:         stream.AccessType,
		SubscriptionTiers:  stream.SubscriptionTiers,
		RentalPrice:        stream.RentalPrice,
		RentalDuration:     stream.RentalDuration,
		PurchasePrice:      stream.PurchasePrice,
		PpvPrice:           stream.PPVPrice,
		AvailableQualities: stream.AvailableQualities,
		DefaultQuality:     stream.DefaultQuality,
		Genre:              stream.Genre,
		Tags:               stream.Tags,
		Directors:          stream.Directors,
		Producers:          stream.Producers,
		Studio:             stream.Studio,
		Language:           stream.Language,
		Country:            stream.Country,
		ReleaseDate:        timestamppb.New(stream.ReleaseDate),
		SeriesId:           stream.SeriesID,
		SeasonNumber:       stream.SeasonNumber,
		EpisodeNumber:      stream.EpisodeNumber,
		ViewCount:          stream.ViewCount,
		LikeCount:          stream.LikeCount,
		DislikeCount:       stream.DislikeCount,
		AverageRating:      float32(stream.AverageRating),
		TotalRevenue:       stream.TotalRevenue,
		UserId:             stream.UserID,
		UserType:           stream.UserType,
		CategoryId:         stream.CategoryID,
		CategorySlug:       stream.CategorySlug,
		Status:             stream.Status,
		Thumbnail:          stream.Thumbnail,
		Lat:                float32(stream.Lat),
		Lng:                float32(stream.Lng),
		EntityType:         "stream",
		Metrics:            pbMetrics,
		CreatedAt:          timestamppb.New(stream.CreatedAt),
		UpdatedAt:          timestamppb.New(stream.UpdatedAt),
	}

	// Add optional timestamp
	if stream.PublishedAt != nil {
		pbStream.PublishedAt = timestamppb.New(*stream.PublishedAt)
	}

	return pbStream
}

// --- Stub *FromDomain helpers for missing types ---

func (s server) userFromDomain(user *models.User) *searchpb.User {
	if user == nil {
		return nil
	}
	return &searchpb.User{
		Name: user.Username,
	}
}
