package domain

import (
	_ "time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// base model
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt int64          `json:"created_at"`
	UpdatedAt int64          `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// omitempty คือ ถ้า field นั้นเป็นค่า zero value จะไม่ถูกส่งไปใน JSON response
// role สำหรับกำหนดสิทธิ์การเข้าถึงของผู้ใช้
type Role struct {
	BaseModel
	Name string `gorm:"type:varchar(100);unique_index" json:"name"
	validate:"required"`
	Description string       `gorm:"type:text" json:"description"`
	Users       []User       `gorm:"foreignKey:RoleID" json:"users,omitempty"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

type Permission struct {
	BaseModel
	Name        string `gorm:"type:varchar(100);unique_index" json:"name" validate:"required"`
	Description string `gorm:"type:text" json:"description"`
	Roles       []Role `gorm:"many2many:role_permissions;" json:"roles,omitempty"`
}

type User struct {
	BaseModel
	Email              string    `gorm:"type:varchar(100);unique_index" json:"email" validate:"required,email"`
	Password           string    `gorm:"type:varchar(100)" json:"password" validate:"required"`
	FirstName          string    `gorm:"type:varchar(100)" json:"first_name" validate:"required"`
	LastName           string    `gorm:"type:varchar(100)" json:"last_name" validate:"required"`
	Avatar             string    `gorm:"type:varchar(255)" json:"avatar"`
	Phone              string    `gorm:"type:varchar(20)" json:"phone"`
	Address            string    `gorm:"type:text" json:"address"`
	Active             bool      `gorm:"default:true" json:"active"`
	RoleID             uuid.UUID `gorm:"type:uuid" json:"role_id"`
	Role               Role      `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Orders             []Order   `gorm:"foreignKey:UserID" json:"orders,omitempty"`
	Wishlists          []Product `gorm:"many2many:user_wishlists;" json:"wishlists,omitempty"`
	RefreshToken       string    `gorm:"type:text" json:"-"`
	RefreshTokenExpiry int64     `json:"-"`
}

// Category สำหรับจัดกลุ่มสินค้า เช่น เสื้อผ้า รองเท้า อุปกรณ์อิเล็กทรอนิกส์ เป็นต้น
type Category struct {
	BaseModel
	Name        string    `gorm:"type:varchar(100);unique_index" json:"name" validate:"required"`
	Description string    `gorm:"type:text" json:"description"`
	Image       string    `gorm:"type:varchar(255)" json:"image"`
	Products    []Product `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}

// Product สำหรับเก็บข้อมูลสินค้า เช่น ชื่อ ราคา คำอธิบาย รูปภาพ เป็นต้น
type Product struct {
	BaseModel
	Name        string         `gorm:"type:varchar(100);unique_index" json:"name" validate:"required"`
	Description string         `gorm:"type:text" json:"description"`
	Price       float64        `gorm:"type:decimal(10,2)" json:"price" validate:"required,min=0"`
	Stock       int            `gorm:"type:int" json:"stock" validate:"required,min=0"`
	Image       string         `gorm:"type:varchar(255)" json:"image"`
	Images      []ProductImage `gorm:"foreignKey:ProductID" json:"images,omitempty"`
	CategoryID  uuid.UUID      `gorm:"type:uuid" json:"category_id"`
	Category    Category       `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	OrderItems  []OrderItem    `gorm:"foreignKey:ProductID" json:"order_items,omitempty"`
	CartItems   []CartItem     `gorm:"foreignKey:ProductID" json:"cart_items,omitempty"`
}

type ProductImage struct {
	BaseModel
	ProductID uuid.UUID `gorm:"type:uuid" json:"product_id"`
	ImageURL  string    `gorm:"type:varchar(255)" json:"image_url" validate:"required,url"`
}

type Cart struct {
	BaseModel
	UserID     uuid.UUID  `gorm:"type:uuid" json:"user_id"`
	User       User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CartItems  []CartItem `gorm:"foreignKey:CartID" json:"cart_items,omitempty"`
	TotalPrice float64    `gorm:"type:decimal(10,2)" json:"total_price"`
}

// CartItem สำหรับเก็บข้อมูลสินค้าที่อยู่ในตะกร้าของผู้ใช้ เช่น จำนวน ราคา เป็นต้น
type CartItem struct {
	BaseModel
	CartID    uuid.UUID `gorm:"type:uuid" json:"cart_id"`
	Cart      Cart      `gorm:"foreignKey:CartID" json:"cart,omitempty"`
	ProductID uuid.UUID `gorm:"type:uuid" json:"product_id"`
	Product   Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity  int       `gorm:"type:int" json:"quantity" validate:"required,min=1"`
	Price     float64   `gorm:"type:decimal(10,2)" json:"price" validate:"required,min=0"`
}

type Order struct {
	BaseModel
	UserID          uuid.UUID     `gorm:"type:uuid" json:"user_id"`
	User            User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	OrderItems      []OrderItem   `gorm:"foreignKey:OrderID" json:"order_items,omitempty"`
	TotalPrice      float64       `gorm:"type:decimal(10,2)" json:"total_price"`
	Status          string        `gorm:"type:varchar(50)" json:"status"`
	PaymentMethod   string        `gorm:"type:varchar(50)" json:"payment_method"`
	PaymentStatus   string        `gorm:"type:varchar(50)" json:"payment_status"`
	ShippingMethod  string        `gorm:"type:varchar(50)" json:"shipping_method"`
	ShippingStatus  string        `gorm:"type:varchar(50)" json:"shipping_status"`
	ShippingAddress string        `gorm:"type:text" json:"shipping_address"`
	TrackingNumber  string        `gorm:"type:varchar(100)" json:"tracking_number"`
	Notes           string        `gorm:"type:text" json:"notes"`
	Transactions    []Transaction `gorm:"foreignKey:OrderID" json:"transactions,omitempty"`
}

type OrderItem struct {
	BaseModel
	OrderID   uuid.UUID `gorm:"type:uuid" json:"order_id"`
	Order     Order     `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	ProductID uuid.UUID `gorm:"type:uuid" json:"product_id"`
	Product   Product   `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity  int       `gorm:"type:int" json:"quantity" validate:"required,min=1"`
	Price     float64   `gorm:"type:decimal(10,2)" json:"price" validate:"required,min=0"`
}

type Transaction struct {
	BaseModel
	OrderID       uuid.UUID `gorm:"type:uuid" json:"order_id"`
	Order         Order     `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	Amount        float64   `gorm:"type:decimal(10,2)" json:"amount" validate:"required,min=0"`
	PaymentMethod string    `gorm:"type:varchar(50)" json:"payment_method"`
	Status        string    `gorm:"type:varchar(50)" json:"status"`
	TransactionID string    `gorm:"type:varchar(100)" json:"transaction_id"`
	PaymentData   string    `gorm:"type:text" json:"payment_data"`
}
