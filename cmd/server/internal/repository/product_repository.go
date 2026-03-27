package repository //this file belongs to the repository layer
import "github.com/Prasannacharya-3151/go-product-api/cmd/server/internal/models"

//this will be creates the repository struct
type ProductRepository struct {
	products []models.Products
}

//createing a constuctire function
func NewProductRepository() *ProductRepository{

	return &ProductRepository{
		products: []models.Products {
			{ID:1, Name:"Coffee", Price:20},
			{ID:2, Name:"Tea", Price:10 }, //this is called Seed Data
		},
	}
}

func (r *ProductRepository) GetAll() []models.Products{ // r means repository instance purpose is a Return the all the products
	return r.products
}


//adding a new product
func (r *ProductRepository) Create(product models.Products){
	r.products = append(r.products, product)
}