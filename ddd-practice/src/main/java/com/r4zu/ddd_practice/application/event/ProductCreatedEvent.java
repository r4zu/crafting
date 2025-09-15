package com.r4zu.ddd_practice.application.event;

import java.io.Serializable;

public class ProductCreatedEvent implements Serializable {
    private final Long productId;
    private final String productName;
    private final int stock;

    public ProductCreatedEvent(Long productId, String productName, int stock) {
        this.productId = productId;
        this.productName = productName;
        this.stock = stock;
    }

    public Long getProductId() {
        return productId;
    }

    public String getProductName() {
        return productName;
    }

    public int getStock() {
        return stock;
    }
}
