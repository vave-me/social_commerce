// File: search/internal/grpc/service_repository.go
package grpc

import (
	"context"
	"fmt"
	"middleman/managers/internal/domain"
	"time"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"

	"middleman/internal/auth"
	"middleman/internal/rpc"
	"middleman/managers/internal/models"
	"middleman/services/servicespb"
)

// ServiceRepository calls the remote services service (gRPC) as a fallback.
type ServiceRepository struct {
	endpoint string
	auth     *auth.Auth // Optional auth for authenticated calls
}

var _ domain.ServiceRepository = (*ServiceRepository)(nil)

// NewServiceRepository instantiates the gRPC-based fallback repo.

// NewServiceRepositoryWithAuth creates a new ServiceRepository with JWT authentication support
func NewServiceRepository(endpoint string, authInstance *auth.Auth) ServiceRepository {
	return ServiceRepository{
		endpoint: endpoint,
		auth:     authInstance,
	}
}

func (r ServiceRepository) SearchWithTerm(ctx context.Context, term string) ([]*models.Service, error) {
	log.Printf("SearchWithTerm: searching services with term=%s via gRPC", term)

	conn, err := r.dial(ctx)
	if err != nil {
		log.Printf("SearchWithTerm: failed to dial gRPC: %v", err)
		return nil, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)

	// Use GetServicesWithFilter with SearchText filter
	resp, err := client.GetServicesWithFilter(ctx, &servicespb.GetServicesWithFilterRequest{
		SearchText: term,
		Page:       1,
		PageSize:   20,
	})
	if err != nil {
		return nil, fmt.Errorf("GetServicesWithFilter RPC failed: %w", err)
	}

	services := make([]*models.Service, 0, len(resp.GetServices()))
	for _, pbService := range resp.GetServices() {
		services = append(services, r.serviceToDomain(pbService))
	}

	return services, nil
}

func (r ServiceRepository) SuggestServices(ctx context.Context, name string) ([]*models.Service, error) {
	// Use SearchWithTerm as a fallback for suggestions
	return r.SearchWithTerm(ctx, name)
}

// Find retrieves a service by ID from the services microservice (via gRPC).
func (r ServiceRepository) Find(ctx context.Context, serviceID string) (*models.Service, error) {
	log.Printf("Find: retrieving service with ID=%s via gRPC fallback", serviceID)

	conn, err := r.dial(ctx)
	if err != nil {
		log.Printf("Find: failed to dial gRPC: %v", err)
		return nil, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.GetService(ctx, &servicespb.GetServiceRequest{Id: serviceID})
	if err != nil {
		return nil, fmt.Errorf("GetService RPC failed: %w", err)
	}
	return r.serviceToDomain(resp.GetService()), nil
}

// SearchWithFilters calls the remote microservice's GetServicesWithFilters (or similar).
func (r ServiceRepository) SearchServicesWithFilter(ctx context.Context, userID string, categoryID string, categorySlug string, serviceType string, status models.Status, searchText string, minPrice int64, maxPrice int64, availableFrom time.Time, availableTo time.Time, hasVariants bool, negotiable bool, middlemanService bool, userType models.UserType, tags []string, qualifications []string, offset int64, limit int64, lat float64, lng float64, radius int64, page int64, pageSize int64, sortBy string, sortOrder string) ([]*models.Service, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.GetServicesWithFilter(ctx, &servicespb.GetServicesWithFilterRequest{
		CategoryId:     categoryID,
		CategorySlug:   categorySlug,
		ServiceType:    serviceType,
		SearchText:     searchText,
		Qualifications: qualifications,
		//AvailableFrom:    availableFrom,
		//AvailableTo: availableTo,
		//AvailableFrom: availableFrom,
		//AvailableTo: availableTo,

		MinPrice:         minPrice,
		MaxPrice:         maxPrice,
		Tags:             tags,
		Status:           status.String(),
		Negotiable:       negotiable,
		UserType:         userType.String(),
		MiddlemanService: middlemanService,
		HasVariants:      hasVariants,
		Lat:              float32(lat),
		Lng:              float32(lng),
		Radius:           radius,
		Page:             page,
		PageSize:         pageSize,
		SortBy:           sortBy,
		SortOrder:        sortOrder,
	})
	if err != nil {
		return nil, fmt.Errorf("GetServicesWithFilters RPC failed: %w", err)
	}

	var results []*models.Service
	for _, p := range resp.GetServices() {
		domainProd := r.serviceToDomain(p)
		if domainProd != nil {
			results = append(results, domainProd)
		}
	}
	return results, nil
}

// SearchWithFilters calls the remote microservice's GetServicesWithFilters (or similar).
func (r ServiceRepository) SearchServicesWithCategorySlug(
	ctx context.Context,
	categorySlug string,
	page, pageSize int64,
	sortBy, sortOrder string,
) ([]*models.Service, error) {

	conn, err := r.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.GetServicesByCategorySlug(ctx, &servicespb.GetServicesByCategorySlugRequest{
		CategorySlug: categorySlug,
		Page:         page,
		PageSize:     pageSize,
		SortBy:       sortBy,
		SortOrder:    sortOrder,
	})
	if err != nil {
		return nil, fmt.Errorf("GetServicesWithFilters RPC failed: %w", err)
	}

	var results []*models.Service
	for _, p := range resp.GetServices() {
		domainProd := r.serviceToDomain(p)
		if domainProd != nil {
			results = append(results, domainProd)
		}
	}
	return results, nil
}

// SearchWithFilters calls the remote microservice's GetServicesWithFilters (or similar).
func (r ServiceRepository) SearchServicesWithCategory(
	ctx context.Context,
	categoryId string,
	page, pageSize int64,
	sortBy, sortOrder string,
) ([]*models.Service, error) {

	conn, err := r.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.GetServicesByCategory(ctx, &servicespb.GetServicesByCategoryRequest{
		CategoryId: categoryId,
		Page:       page,
		PageSize:   pageSize,
		SortBy:     sortBy,
		SortOrder:  sortOrder,
	})
	if err != nil {
		return nil, fmt.Errorf("GetServicesWithFilters RPC failed: %w", err)
	}

	var results []*models.Service
	for _, p := range resp.GetServices() {
		domainProd := r.serviceToDomain(p)
		if domainProd != nil {
			results = append(results, domainProd)
		}
	}
	return results, nil
}

// Add calls AddService in the remote gRPC service.
func (r ServiceRepository) Add(ctx context.Context, id string, name string, description string, serviceType string, basePrice int64, pricing []string, availability string, providerName string, categoryID string, categorySlug string, descriptionShort string, descriptionLong string, qualifications []string, contact string, faq string, tags []string, status models.Status, userType models.UserType, shippingCost int64, negotiable bool, hasVariants bool, middlemanService bool, attributes []string, options []string, thumbnail string, lat float64, long float64) error {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	_, err = client.AddService(ctx, &servicespb.AddServiceRequest{
		Name:        name,
		Description: description,
		BasePrice:   basePrice,
		CategoryId:  categoryID,
		Tags:        tags,
	})
	return err
}

// UpdateServicePriceOnly calls UpdateService with only price change (legacy method for backward compatibility)
func (r ServiceRepository) UpdateServicePriceOnly(ctx context.Context, serviceID string, price int64) error {
	conn, err := r.dial(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	_, err = client.UpdateService(ctx, &servicespb.UpdateServiceRequest{
		Id:        serviceID,
		BasePrice: price,
	})
	return err
}

// Remove calls RemoveService in the remote gRPC service.
func (r ServiceRepository) Remove(ctx context.Context, serviceID, userID string) error {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	_, err = client.RemoveService(ctx, &servicespb.RemoveServiceRequest{
		Id: serviceID,
	})
	return err
}

// serviceToDomain converts a servicespb.Service into our internal models.Service.
func (r ServiceRepository) serviceToDomain(pb *servicespb.Service) *models.Service {
	if pb == nil {
		return nil
	}
	attrs := make([]models.Attribute, len(pb.GetAttributes()))
	for i, a := range pb.GetAttributes() {
		attrs[i] = models.Attribute{
			Key:   a.GetKey(),
			Value: a.GetValue(),
		}
	}
	opts := make([]models.Option, len(pb.GetOptions()))
	for i, o := range pb.GetOptions() {
		opts[i] = models.Option{
			Name:  o.GetName(),
			Value: o.GetValue(),
			Price: float64(o.GetPrice()),
		}
	}

	return &models.Service{
		ID:               pb.GetId(),
		Name:             pb.GetName(),
		Description:      pb.GetDescription(),
		BasePrice:        pb.GetBasePrice(),
		UserID:           pb.GetUserId(),
		CategoryID:       pb.GetCategoryId(),
		Tags:             pb.GetTags(),
		Attributes:       attrs,
		Status:           pb.GetStatus(),
		Negotiable:       pb.GetNegotiable(),
		MiddlemanService: pb.GetMiddlemanService(),
		UserType:         pb.GetUserType(),
		ShippingCost:     pb.GetShippingCost(),
		HasVariants:      pb.GetHasVariants(),
		Options:          opts,
		Lat:              float64(pb.GetLat()),
		Lng:              float64(pb.GetLng()),
		Thumbnail:        pb.GetThumbnail(),
	}
}

// dial sets up a gRPC connection with the microservice endpoint.
// dial sets up a gRPC connection with the microservice endpoint
func (r ServiceRepository) dial(ctx context.Context) (*grpc.ClientConn, error) {
	return rpc.Dial(ctx, r.endpoint)
}

func (r ServiceRepository) dialWithAuth(ctx context.Context) (*grpc.ClientConn, error) {
	// Use authenticated dial if auth is available, otherwise use regular dial
	return rpc.DialWithAuth(ctx, r.endpoint, r.auth)
}

// GetServices retrieves services with pagination
func (r ServiceRepository) GetServices(ctx context.Context, page, pageSize int64, sortBy, sortOrder string) ([]*models.Service, int64, error) {
	conn, err := r.dial(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.GetServices(ctx, &servicespb.GetServicesRequest{
		Page:      page,
		PageSize:  pageSize,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("GetServices RPC failed: %w", err)
	}

	services := make([]*models.Service, 0, len(resp.GetServices()))
	for _, pbService := range resp.GetServices() {
		services = append(services, r.serviceToDomain(pbService))
	}

	return services, resp.GetTotalCount(), nil
}

// Update updates a service
func (r ServiceRepository) Update(ctx context.Context, serviceID string, service *models.Service) (string, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)

	// Convert attributes and options to protobuf format
	var pbAttributes []*servicespb.Attribute
	var pbOptions []*servicespb.Option

	resp, err := client.UpdateService(ctx, &servicespb.UpdateServiceRequest{
		Id:               serviceID,
		Name:             service.Name,
		Description:      service.Description,
		ServiceType:      service.ServiceType,
		BasePrice:        service.BasePrice,
		Pricing:          service.Pricing,
		Availability:     service.Availability,
		ProviderName:     service.ProviderName,
		CategoryId:       service.CategoryID,
		CategorySlug:     service.CategorySlug,
		DescriptionShort: service.DescriptionShort,
		DescriptionLong:  service.DescriptionLong,
		Qualifications:   service.Qualifications,
		Contact:          service.Contact,
		Faq:              service.Faq,
		Tags:             service.Tags,
		Status:           service.Status,
		UserType:         service.UserType,
		ShippingCost:     service.ShippingCost,
		HasVariants:      service.HasVariants,
		MiddlemanService: service.MiddlemanService,
		Negotiable:       service.Negotiable,
		Attributes:       pbAttributes,
		Options:          pbOptions,
		Thumbnail:        service.Thumbnail,
		Lat:              float32(service.Lat),
		Lng:              float32(service.Lng),
	})
	if err != nil {
		return "", fmt.Errorf("UpdateService RPC failed: %w", err)
	}

	return resp.GetId(), nil
}

// GetCatalog retrieves user's service catalog
func (r ServiceRepository) GetCatalog(ctx context.Context, page, pageSize int64, sortBy, sortOrder string) ([]*models.Service, int64, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.GetCatalog(ctx, &servicespb.GetCatalogRequest{
		Page:      page,
		PageSize:  pageSize,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("GetCatalog RPC failed: %w", err)
	}

	services := make([]*models.Service, 0, len(resp.GetServices()))
	for _, pbService := range resp.GetServices() {
		services = append(services, r.serviceToDomain(pbService))
	}

	return services, resp.GetTotalCount(), nil
}

// GetPublicCatalog retrieves user's public service catalog
func (r ServiceRepository) GetPublicCatalog(ctx context.Context, userID string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Service, int64, error) {
	conn, err := r.dial(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.GetPublicCatalog(ctx, &servicespb.GetPublicCatalogRequest{
		UserId:    userID,
		Page:      page,
		PageSize:  pageSize,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("GetPublicCatalog RPC failed: %w", err)
	}

	services := make([]*models.Service, 0, len(resp.GetServices()))
	for _, pbService := range resp.GetServices() {
		services = append(services, r.serviceToDomain(pbService))
	}

	return services, resp.GetTotalCount(), nil
}

// UpdateServicePrice updates service price
func (r ServiceRepository) UpdateServicePrice(ctx context.Context, serviceID string, newPrice, oldPrice int64) error {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	_, err = client.UpdateServicePrice(ctx, &servicespb.UpdateServicePriceRequest{

		Id:       serviceID,
		NewPrice: newPrice,
		OldPrice: oldPrice,
	})
	if err != nil {
		return fmt.Errorf("UpdateServicePrice RPC failed: %w", err)
	}

	return nil
}

// IncreaseServicePrice increases service price
func (r ServiceRepository) IncreaseServicePrice(ctx context.Context, serviceID string, price int64) (int64, int64, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.IncreaseServicePrice(ctx, &servicespb.IncreaseServicePriceRequest{
		ServiceId: serviceID,
		Price:     price,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("IncreaseServicePrice RPC failed: %w", err)
	}

	return resp.GetOldPrice(), resp.GetNewPrice(), nil
}

// DecreaseServicePrice decreases service price
func (r ServiceRepository) DecreaseServicePrice(ctx context.Context, serviceID string, newPrice int64) (int64, int64, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.DecreaseServicePrice(ctx, &servicespb.DecreaseServicePriceRequest{

		ServiceId: serviceID,
		NewPrice:  newPrice,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("DecreaseServicePrice RPC failed: %w", err)
	}

	return resp.GetOldPrice(), resp.GetNewPrice(), nil
}

// RebrandService rebrands a service
func (r ServiceRepository) RebrandService(ctx context.Context, serviceID string, service *models.Service) error {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)

	// Convert attributes and options to protobuf format
	var pbAttributes []*servicespb.Attribute
	var pbOptions []*servicespb.Option

	_, err = client.RebrandService(ctx, &servicespb.RebrandServiceRequest{
		Id:               serviceID,
		Name:             service.Name,
		Description:      service.Description,
		BasePrice:        service.BasePrice,
		Pricing:          service.Pricing,
		Availability:     service.Availability,
		ProviderName:     service.ProviderName,
		CategoryId:       service.CategoryID,
		CategorySlug:     service.CategorySlug,
		DescriptionShort: service.DescriptionShort,
		DescriptionLong:  service.DescriptionLong,
		Qualifications:   service.Qualifications,
		Contact:          service.Contact,
		Faq:              service.Faq,
		Tags:             service.Tags,
		Status:           service.Status,
		UserType:         service.UserType,
		ShippingCost:     service.ShippingCost,
		HasVariants:      service.HasVariants,
		MiddlemanService: service.MiddlemanService,
		Negotiable:       service.Negotiable,
		Attributes:       pbAttributes,
		Options:          pbOptions,
		Thumbnail:        service.Thumbnail,
		Lat:              float32(service.Lat),
		Lng:              float32(service.Lng),
	})
	if err != nil {
		return fmt.Errorf("RebrandService RPC failed: %w", err)
	}

	return nil
}

// AdjustServiceStock adjusts service stock
func (r ServiceRepository) AdjustServiceStock(ctx context.Context, serviceID string, newStock int64) (int64, int64, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.AdjustServiceStock(ctx, &servicespb.AdjustServiceStockRequest{

		ServiceId: serviceID,
		NewStock:  newStock,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("AdjustServiceStock RPC failed: %w", err)
	}

	return resp.GetOldStock(), resp.GetNewStock(), nil
}

// ArchiveService archives a service
func (r ServiceRepository) ArchiveService(ctx context.Context, serviceID string) (bool, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.ArchiveService(ctx, &servicespb.ArchiveServiceRequest{

		ServiceId: serviceID,
	})
	if err != nil {
		return false, fmt.Errorf("ArchiveService RPC failed: %w", err)
	}

	return resp.GetArchived(), nil
}

// MarkServiceSold marks a service as sold
func (r ServiceRepository) MarkServiceSold(ctx context.Context, serviceID string) (string, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.MarkServiceSold(ctx, &servicespb.MarkServiceSoldRequest{

		ServiceId: serviceID,
	})
	if err != nil {
		return "", fmt.Errorf("MarkServiceSold RPC failed: %w", err)
	}

	return resp.GetStatus(), nil
}

// MarkServiceLeased marks a service as leased
func (r ServiceRepository) MarkServiceLeased(ctx context.Context, serviceID string, monthlyPrice, leaseTermMonths int64) (string, error) {
	conn, err := r.dialWithAuth(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	client := servicespb.NewServicesServiceClient(conn)
	resp, err := client.MarkServiceLeased(ctx, &servicespb.MarkServiceLeasedRequest{

		ServiceId:       serviceID,
		MonthlyPrice:    monthlyPrice,
		LeaseTermMonths: leaseTermMonths,
	})
	if err != nil {
		return "", fmt.Errorf("MarkServiceLeased RPC failed: %w", err)
	}

	return resp.GetStatus(), nil
}

// ========== Handler-compatible method names (aliases to existing methods) ==========

// CreateService is an alias for Add (for handler compatibility)
func (r ServiceRepository) CreateService(ctx context.Context, name, description, serviceType string, basePrice int64, pricing []string, availability string, providerName, categoryID, categorySlug string, descriptionShort, descriptionLong string, qualifications []string, contact, faq string, tags []string, status models.Status, userType models.UserType, shippingCost int64, negotiable, hasVariants, middlemanService bool, attributes []string, options []string, thumbnail string, lat, long float64) error {
	// Generate a service ID if not provided
	serviceID := "svc_" + fmt.Sprintf("%d", time.Now().UnixNano())
	return r.Add(ctx, serviceID, name, description, serviceType, basePrice, pricing, availability, providerName, categoryID, categorySlug, descriptionShort, descriptionLong, qualifications, contact, faq, tags, status, userType, shippingCost, negotiable, hasVariants, middlemanService, attributes, options, thumbnail, lat, long)
}

// GetServiceByID is an alias for Find (for handler compatibility)
func (r ServiceRepository) GetServiceByID(ctx context.Context, serviceID string) (*models.Service, error) {
	return r.Find(ctx, serviceID)
}

// DeleteService is an alias for Remove (for handler compatibility)
func (r ServiceRepository) DeleteService(ctx context.Context, serviceID, userID string) error {
	return r.Remove(ctx, serviceID, userID)
}

// UpdateServiceDetails is an alias for Update (for handler compatibility)
func (r ServiceRepository) UpdateServiceDetails(ctx context.Context, serviceID string, service *models.Service) (string, error) {
	return r.Update(ctx, serviceID, service)
}

// GetAllServices is an alias for GetServices (for handler compatibility)
func (r ServiceRepository) GetAllServices(ctx context.Context, page, pageSize int64, sortBy, sortOrder string) ([]*models.Service, int64, error) {
	return r.GetServices(ctx, page, pageSize, sortBy, sortOrder)
}

// SearchServicesByName is an alias for SearchWithTerm (for handler compatibility)
func (r ServiceRepository) SearchServicesByName(ctx context.Context, name string) ([]*models.Service, error) {
	return r.SearchWithTerm(ctx, name)
}

// GetServiceSuggestions is an alias for SuggestServices (for handler compatibility)
func (r ServiceRepository) GetServiceSuggestions(ctx context.Context, name string) ([]*models.Service, error) {
	return r.SuggestServices(ctx, name)
}

// SearchServicesAdvanced is an alias for SearchServicesWithFilter (for handler compatibility)
func (r ServiceRepository) SearchServicesAdvanced(ctx context.Context, categoryID, categorySlug, serviceType string, userID string, status models.Status, searchText string, minPrice, maxPrice int64, availableFrom, availableTo time.Time, hasVariants, negotiable, middlemanService bool, userType models.UserType, tags, qualifications []string, offset int64, limit int64, lat, lng float64, radius int64, page, pageSize int64, sortBy, sortOrder string) ([]*models.Service, error) {
	return r.SearchServicesWithFilter(ctx, categoryID, categorySlug, serviceType, userID, status, searchText, minPrice, maxPrice, availableFrom, availableTo, hasVariants, negotiable, middlemanService, userType, tags, qualifications, offset, limit, lat, lng, radius, page, pageSize, sortBy, sortOrder)
}

// GetServicesByCategorySlug is an alias for SearchServicesWithCategorySlug (for handler compatibility)
func (r ServiceRepository) GetServicesByCategorySlug(ctx context.Context, categorySlug string, page int64, pageSize int64, sortBy string, sortOrder string) ([]*models.Service, error) {
	return r.SearchServicesWithCategorySlug(ctx, categorySlug, page, pageSize, sortBy, sortOrder)
}

// GetServicesByCategoryID is an alias for SearchServicesWithCategory (for handler compatibility)
func (r ServiceRepository) GetServicesByCategoryID(ctx context.Context, categoryID string, page int64, pageSize int64, sortBy string, sortOrder string) ([]*models.Service, error) {
	return r.SearchServicesWithCategory(ctx, categoryID, page, pageSize, sortBy, sortOrder)
}

// GetServiceCatalog is an alias for GetCatalog (for handler compatibility)
func (r ServiceRepository) GetServiceCatalog(ctx context.Context, page, pageSize int64, sortBy, sortOrder string) ([]*models.Service, int64, error) {
	return r.GetCatalog(ctx, page, pageSize, sortBy, sortOrder)
}

// GetPublicServiceCatalog is an alias for GetPublicCatalog (for handler compatibility)
func (r ServiceRepository) GetPublicServiceCatalog(ctx context.Context, userID string, page, pageSize int64, sortBy, sortOrder string) ([]*models.Service, int64, error) {
	return r.GetPublicCatalog(ctx, userID, page, pageSize, sortBy, sortOrder)
}

// UpdateServicePriceForUser is an alias for UpdateServicePrice (for handler compatibility)
func (r ServiceRepository) UpdateServicePriceForUser(ctx context.Context, serviceID string, newPrice, oldPrice int64) error {
	return r.UpdateServicePrice(ctx, serviceID, newPrice, oldPrice)
}

// IncreaseServicePriceBy is an alias for IncreaseServicePrice (for handler compatibility)
func (r ServiceRepository) IncreaseServicePriceBy(ctx context.Context, serviceID string, increaseAmount int64) (int64, int64, error) {
	return r.IncreaseServicePrice(ctx, serviceID, increaseAmount)
}

// DecreaseServicePriceTo is an alias for DecreaseServicePrice (for handler compatibility)
func (r ServiceRepository) DecreaseServicePriceTo(ctx context.Context, serviceID string, newPrice int64) (int64, int64, error) {
	return r.DecreaseServicePrice(ctx, serviceID, newPrice)
}

// UpdateServiceBranding is an alias for RebrandService (for handler compatibility)
func (r ServiceRepository) UpdateServiceBranding(ctx context.Context, serviceID string, service *models.Service) error {
	return r.RebrandService(ctx, serviceID, service)
}

// AdjustServiceInventory is an alias for AdjustServiceStock (for handler compatibility)
func (r ServiceRepository) AdjustServiceInventory(ctx context.Context, serviceID string, newStock int64) (int64, int64, error) {
	return r.AdjustServiceStock(ctx, serviceID, newStock)
}

// ArchiveUserService is an alias for ArchiveService (for handler compatibility)
func (r ServiceRepository) ArchiveUserService(ctx context.Context, serviceID string) (bool, error) {
	return r.ArchiveService(ctx, serviceID)
}

// MarkServiceAsSold is an alias for MarkServiceSold (for handler compatibility)
func (r ServiceRepository) MarkServiceAsSold(ctx context.Context, serviceID string) (string, error) {
	return r.MarkServiceSold(ctx, serviceID)
}

// MarkServiceAsLeased is an alias for MarkServiceLeased (for handler compatibility)
func (r ServiceRepository) MarkServiceAsLeased(ctx context.Context, serviceID string, monthlyPrice, leaseTermMonths int64) (string, error) {
	return r.MarkServiceLeased(ctx, serviceID, monthlyPrice, leaseTermMonths)
}
