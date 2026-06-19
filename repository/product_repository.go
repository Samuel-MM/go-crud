package repository

import (
	"go-api/model"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		db,
	}
}

// func (pr *ProductRepository) GetProducts() ([]model.Product, error) {
// 	query := "SELECT id, product_name, price FROM product"
// 	rows, err := pr.connection.Query(query)

// 	if err != nil {
// 		fmt.Println(err)
// 		return []model.Product{}, err
// 	}
// 	defer rows.Close()

// 	var productList []model.Product

// 	for rows.Next() {
// 		var productObj model.Product
// 		err = rows.Scan(
// 			&productObj.ID,
// 			&productObj.Name,
// 			&productObj.Price,
// 		)
// 		if err != nil {
// 			fmt.Println(err)
// 			return []model.Product{}, err
// 		}
// 		productList = append(productList, productObj)
// 	}

// 	return productList, nil
// }

func (pr *ProductRepository) GetProducts() ([]model.Product, error) {
	var productList []model.Product

	err := pr.db.Find(&productList).Error

	return productList, err
}

// func (pr *ProductRepository) CreateProduct(product model.Product) (int, error) {
// 	var id int
// 	query, err := pr.connection.Prepare("INSERT INTO product" +
// 		"(product_name, price)" +
// 		" VALUES ($1, $2) RETURNING id")
// 	if err != nil {
// 		fmt.Println(err)
// 		return 0, err
// 	}

// 	defer query.Close()
// 	err = query.QueryRow(product.Name, product.Price).Scan(&id)

// 	if err != nil {
// 		fmt.Println(err)
// 		return 0, err
// 	}

// 	return id, nil
// }

func (pr *ProductRepository) CreateProduct(product model.Product) (int, error) {
	err := pr.db.Create(&product).Error

	return product.ID, err
}

// func (pr *ProductRepository) GetProductById(id_product int) (*model.Product, error) {

// 	var product model.Product

// 	query, err := pr.connection.Prepare("SELECT * FROM product where id = $1")
// 	if err != nil {
// 		fmt.Println(err)
// 		return nil, err
// 	}

// 	err = query.QueryRow(id_product).Scan(&product.ID, &product.Name, &product.Price)

// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return nil, nil
// 		}
// 		fmt.Println(err)
// 		return nil, err
// 	}
// 	query.Close()
// 	return &product, nil
// }

func (pr *ProductRepository) GetProductById (id int) (*model.Product, error) {
	var product model.Product

	err := pr.db.First(&product, id).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &product, err
}

// func (pr *ProductRepository) DeleteProduct(id_product int) error {
// 	query, err := pr.connection.Prepare("DELETE FROM product where id = $1")
// 	if err != nil {
// 		fmt.Println(err)
// 		return err
// 	}

// 	defer query.Close()

// 	_, err = query.Exec(id_product)

// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

func (pr *ProductRepository) DeleteProduct (id int) error {
	return pr.db.Delete(&model.Product{}, id).Error
}