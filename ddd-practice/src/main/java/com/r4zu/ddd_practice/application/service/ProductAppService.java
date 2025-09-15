package com.r4zu.ddd_practice.application.service;

import com.r4zu.ddd_practice.application.dto.CreateProductDto;
import com.r4zu.ddd_practice.application.event.ProductCreatedEvent;
import com.r4zu.ddd_practice.domain.model.Money;
import com.r4zu.ddd_practice.domain.model.Product;
import com.r4zu.ddd_practice.domain.repository.ProductRepository;
import org.springframework.amqp.rabbit.core.RabbitTemplate;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class ProductAppService {
    private final ProductRepository productRepository;
    private final RabbitTemplate rabbitTemplate;

    public ProductAppService(ProductRepository productRepository, RabbitTemplate rabbitTemplate) {
        this.productRepository = productRepository;
        this.rabbitTemplate = rabbitTemplate;
    }

    @Transactional
    public Product createProduct(CreateProductDto dto) {
        Product product = new Product(null, dto.name(), new Money(dto.price()), dto.stock());
        Product savedProduct = productRepository.save(product);

        rabbitTemplate.convertAndSend(
                "product.exchange", "product.created",
                new ProductCreatedEvent(
                        savedProduct.getId(),
                        savedProduct.getName(),
                        savedProduct.getStock()
                )
        );
        return savedProduct;
    }
}
