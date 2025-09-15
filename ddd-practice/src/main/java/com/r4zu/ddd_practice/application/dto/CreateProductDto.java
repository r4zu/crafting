package com.r4zu.ddd_practice.application.dto;

import java.math.BigDecimal;

public record CreateProductDto(String name, BigDecimal price, int stock) {
}
