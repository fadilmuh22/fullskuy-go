package doc

import (
	uuid "github.com/satori/go.uuid"

	"github.com/fadilmuh22/fullskuy/internal/db"
	"github.com/fadilmuh22/fullskuy/internal/model"
)

type PostClean struct {
	db.Post
	User struct {
		db.User
		Posts []db.Post `json:"-"`
	} `json:"user"`
}

type PostBody struct {
	db.Post
	ID     uuid.UUID `json:"-"`
	UserID uuid.UUID `json:"-"`
	User   db.User   `json:"-"`
}

// swagger:route GET /product product listPosts
// List all products.
// responses:
//
//	200: productsResponse
//
// swagger:response productsResponse
type PostsResponse struct {
	// in:body
	Body struct {
		model.BasicResponse
		Data []PostClean
	} `json:"data"`
}

// swagger:route GET /product/{id} product getPost
// Get a product by id.
// responses:
//
//	200: productResponse
//
// swagger:response productResponse
type PostResponse struct {
	// in: body
	Body struct {
		model.BasicResponse
		Data PostClean `json:"data"`
	}
}

// swagger:route POST /product product createPost
// Create a new product.
// responses:
//
//	200: productResponse
//
// swagger:parameters createPost
type PostCreateBody struct {
	// in:body
	Body PostBody
}

// swagger:route PUT /product/{id} product updatePost
// Update a product by id.
// responses:
//
//	200: productResponse
//
// swagger:parameters updatePost
type PostUpdateBody struct {
	// in:path
	// required:true
	ID uuid.UUID `json:"id"`
	// in:body
	Body PostBody
}

// swagger:route DELETE /product/{id} product deletePost
// Delete a product by id.
// responses:
//
//	200: productResponse
//
// swagger:parameters getPost deletePost
type PostParams struct {
	// in:path
	// required:true
	ID int `json:"id"`
}
