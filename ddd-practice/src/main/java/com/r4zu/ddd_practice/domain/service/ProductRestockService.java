package com.r4zu.ddd_practice.domain.service;

import com.r4zu.ddd_practice.domain.model.Product;
import com.r4zu.ddd_practice.domain.repository.ProductRepository;
import org.springframework.stereotype.Service;

import java.util.List;

@Service
public class ProductRestockService {
    private final ProductRepository productRepository;

    public ProductRestockService(ProductRepository productRepository) {
        this.productRepository = productRepository;
    }

    public void restockLowStockProducts(int restockThreshold, int restockQuantity) {
        List<Product> lowStockProducts = productRepository.findProductsWithLowStock(restockThreshold);
        for (Product product : lowStockProducts) {
            product.addStock(restockQuantity);
            productRepository.save(product);
        }
    }
}
