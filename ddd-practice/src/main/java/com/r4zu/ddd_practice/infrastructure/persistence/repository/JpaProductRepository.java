package com.r4zu.ddd_practice.infrastructure.persistence.repository;

import com.r4zu.ddd_practice.domain.model.Money;
import com.r4zu.ddd_practice.domain.model.Product;
import com.r4zu.ddd_practice.domain.repository.ProductRepository;
import com.r4zu.ddd_practice.infrastructure.persistence.entity.ProductEntity;
import org.springframework.stereotype.Repository;

import java.util.List;
import java.util.Optional;
import java.util.stream.Collectors;

@Repository
public class JpaProductRepository implements ProductRepository {
    final ProductJpaRepository jpaRepository;

    public JpaProductRepository(ProductJpaRepository jpaRepository) {
        this.jpaRepository = jpaRepository;
    }

    @Override
    public Product save(Product product) {
        ProductEntity entity = toEntity(product);
        ProductEntity savedEntity = jpaRepository.save(entity);
        return toDomain(savedEntity);
    }

    @Override
    public Optional<Product> findById(Long id) {
        return jpaRepository.findById(id).map(this::toDomain);
    }

    @Override
    public List<Product> findProductsWithLowStock(int stockThreshold) {
        return jpaRepository.findByStockLessThanEqual(stockThreshold)
                .stream()
                .map(this::toDomain)
                .collect(Collectors.toList());
    }

    private ProductEntity toEntity(Product product) {
        return new ProductEntity(
                product.getId(),
                product.getName(),
                product.getPrice().amount(),
                product.getStock()
        );
    }

    private Product toDomain(ProductEntity entity) {
        return new Product(
                entity.getId(),
                entity.getName(),
                new Money(entity.getPrice()),
                entity.getStock()
        );
    }
}
