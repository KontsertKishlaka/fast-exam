# ER-ДИАГРАММА СХЕМЫ БД "ЧУДО ОБУВЬ" (3НФ)

Схема нормализована до третьей нормальной формы (3НФ). По требованию КИМ на ER-диаграмме показаны таблицы, атрибуты, первичные ключи (`PK`), внешние ключи (`FK`) и связи между ними без типов данных. Для сдачи в реальном проекте схему нужно воспроизвести в Draw.io или pgAdmin ERD Tool и экспортировать в `.pdf`.

```mermaid
erDiagram
    roles ||--o{ users : "role_id"
    users ||--o{ orders : "user_id"
    categories ||--o{ products : "category_id"
    subcategories ||--o{ products : "subcategory_id"
    manufacturers ||--o{ products : "manufacturer_id"
    products ||--o{ stock_items : "product_id"
    sizes ||--o{ stock_items : "size_id"
    products ||--o{ order_items : "product_id"
    sizes ||--o{ order_items : "size_id"
    orders ||--o{ order_items : "order_id"

    roles {
        id PK
        name
    }

    users {
        id PK
        last_name
        first_name
        middle_name
        login
        role_id FK
    }

    categories {
        id PK
        name
    }

    subcategories {
        id PK
        name
    }

    manufacturers {
        id PK
        name
    }

    products {
        id PK
        category_id FK
        subcategory_id FK
        manufacturer_id FK
        name
        image_name
        composition
        description
        price
    }

    sizes {
        id PK
        value
    }

    stock_items {
        id PK
        product_id FK
        size_id FK
        quantity
    }

    orders {
        id PK
        user_id FK
        order_date
    }

    order_items {
        id PK
        order_id FK
        product_id FK
        size_id FK
        quantity
        unit_price
    }
```
