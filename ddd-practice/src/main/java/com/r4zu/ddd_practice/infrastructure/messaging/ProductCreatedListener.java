package com.r4zu.ddd_practice.infrastructure.messaging;

import com.r4zu.ddd_practice.application.event.ProductCreatedEvent;
import org.springframework.amqp.rabbit.annotation.RabbitListener;
import org.springframework.stereotype.Component;

@Component
public class ProductCreatedListener {
    @RabbitListener(queues = "product.created.event")
    public void handleProductCreatedEvent(ProductCreatedEvent event) {
        System.out.println("Received ProductCreatedEvent for product: " + event.getProductName() + " with ID: " + event.getProductId());
        try {
            Thread.sleep(2000);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        System.out.println("Processing completed for ProductCreatedEvent.");
    }
}
