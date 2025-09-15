package com.r4zu.ddd_practice.infrastructure.persistence.repository;

import com.r4zu.ddd_practice.infrastructure.persistence.entity.ProductEntity;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;

import java.util.List;

public interface ProductJpaRepository extends JpaRepository<ProductEntity, Long> {
    @Query("select p from ProductEntity p where p.stock <= ?1")
    List<ProductEntity> findByStockLessThanEqual(int stockThreshold);
}
