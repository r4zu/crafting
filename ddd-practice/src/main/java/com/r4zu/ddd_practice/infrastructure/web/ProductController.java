package com.r4zu.ddd_practice.infrastructure.web;

import com.r4zu.ddd_practice.application.dto.CreateProductDto;
import com.r4zu.ddd_practice.application.service.ProductAppService;
import com.r4zu.ddd_practice.domain.model.Product;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/products")
public class ProductController {
    private final ProductAppService productAppService;

    public ProductController(ProductAppService productAppService) {
        this.productAppService = productAppService;
    }

    @PostMapping
    public ResponseEntity<Product> createProduct(@RequestBody CreateProductDto dto) {
        Product newProduct = productAppService.createProduct(dto);
        return ResponseEntity.ok(newProduct);
    }
}
