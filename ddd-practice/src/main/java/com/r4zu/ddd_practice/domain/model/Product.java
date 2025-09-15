package com.r4zu.ddd_practice.domain.model;

import com.r4zu.ddd_practice.domain.exception.InvalidProductException;

import java.math.BigDecimal;

public class Product {
    private Long id;
    private String name;
    private Money price;
    private int stock;

    public Product(Long id, String name, Money price, int stock) {
        if (name == null || name.isBlank()) {
            throw new InvalidProductException("Product name cannot be empty.");
        }
        if (stock < 0) {
            throw new InvalidProductException("Initial stock cannot be negative.");
        }

        this.id = id;
        this.name = name;
        this.price = price;
        this.stock = stock;
    }

    public void addStock(int quantity) {
        if (quantity <= 0) {
            throw new InvalidProductException("Quantity to add must be positive.");
        }
        this.stock += quantity;
    }

    public void removeStock(int quantity) {
        if (quantity <= 0) {
            throw new InvalidProductException("Quantity to add must be positive.");
        }
        if (this.stock < quantity) {
            throw new InvalidProductException("Not enough stock available.");
        }
        this.stock -= quantity;
    }

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public String getName() {
        return name;
    }

    public void setName(String name) {
        this.name = name;
    }

    public Money getPrice() {
        return price;
    }

    public void setPrice(Money price) {
        this.price = price;
    }

    public int getStock() {
        return stock;
    }

    public void setStock(int stock) {
        this.stock = stock;
    }
}
