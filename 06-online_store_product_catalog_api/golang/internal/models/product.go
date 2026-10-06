package models

// Product is one item in the catalog, as the course stores it in DynamoDB.
//
// Two sets of tags, because two different things read this struct: the
// dynamodbav tags name the attributes in the table, the json tags name the
// fields in API responses. They match here, but neither reads the other.
//
// "title", not "name": name is a reserved word in DynamoDB expressions.
type Product struct {
	ID          string  `dynamodbav:"id" json:"id"`
	Title       string  `dynamodbav:"title" json:"title"`
	Category    string  `dynamodbav:"category" json:"category"`
	Description string  `dynamodbav:"description" json:"description"`
	Price       float64 `dynamodbav:"price" json:"price"`

	// Starts at 1 and goes up by one on every update. A PUT must send the
	// version it read, so two people can't silently overwrite each other.
	Version int `dynamodbav:"version" json:"version"`

	// Audit fields: ISO 8601 timestamps, and who made the change. Filled in when
	// a product is written (module 2); omitempty leaves them out until then.
	CreatedAt string `dynamodbav:"created_at,omitempty" json:"created_at,omitempty"`
	CreatedBy string `dynamodbav:"created_by,omitempty" json:"created_by,omitempty"`
	UpdatedAt string `dynamodbav:"updated_at,omitempty" json:"updated_at,omitempty"`
	UpdatedBy string `dynamodbav:"updated_by,omitempty" json:"updated_by,omitempty"`

	// The product's photo in S3, set by the S3 trigger once a photo really
	// lands - never by a POST or PUT. omitempty leaves them out until then.
	ImageKey        string `dynamodbav:"image_key,omitempty" json:"image_key,omitempty"`
	ImageSize       int64  `dynamodbav:"image_size,omitempty" json:"image_size,omitempty"`
	ImageUploadedAt string `dynamodbav:"image_uploaded_at,omitempty" json:"image_uploaded_at,omitempty"`
}
