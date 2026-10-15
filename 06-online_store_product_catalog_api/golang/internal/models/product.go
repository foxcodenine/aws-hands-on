package models

// Product is a catalog item stored in DynamoDB and returned by the API.
// dynamodbav tags set the field names in DynamoDB.
// json tags set the field names in API responses.
//
// "title", not "name": name is a reserved word in DynamoDB expressions.
type Product struct {
	ID          string  `dynamodbav:"id" json:"id"`
	Title       string  `dynamodbav:"title" json:"title"`
	Category    string  `dynamodbav:"category" json:"category"`
	Description string  `dynamodbav:"description" json:"description"`
	Price       float64 `dynamodbav:"price" json:"price"`

	// Version starts at 1 and increases after each successful PUT.
	// The client must send the current version, or the update is rejected.
	Version int `dynamodbav:"version" json:"version"`

	// Record when the product was created or updated, and who did it.
	// Times are ISO 8601 strings, e.g. "2026-10-15T10:00:00Z".
	// omitempty leaves out fields that are empty.
	CreatedAt string `dynamodbav:"created_at,omitempty" json:"created_at,omitempty"`
	CreatedBy string `dynamodbav:"created_by,omitempty" json:"created_by,omitempty"`
	UpdatedAt string `dynamodbav:"updated_at,omitempty" json:"updated_at,omitempty"`
	UpdatedBy string `dynamodbav:"updated_by,omitempty" json:"updated_by,omitempty"`

	// Photo details: the S3 path, size in bytes and upload time.
	// Set by process_image after the photo is uploaded to S3.
	// omitempty leaves out fields that are empty.
	ImageKey        string `dynamodbav:"image_key,omitempty" json:"image_key,omitempty"`
	ImageSize       int64  `dynamodbav:"image_size,omitempty" json:"image_size,omitempty"`
	ImageUploadedAt string `dynamodbav:"image_uploaded_at,omitempty" json:"image_uploaded_at,omitempty"`
}
