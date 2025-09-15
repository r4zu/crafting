package com.r4zu.ddd_practice.domain.repository;

import com.r4zu.ddd_practice.domain.model.Product;

import java.util.List;
import java.util.Optional;

public interface ProductRepository {
    Product save(Product product);
    Optional<Product> findById(Long id);
    List<Product> findProductsWithLowStock(int restockThreshold);
}
