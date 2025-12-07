from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import psycopg2
import os
from kafka import KafkaProducer
import json
import uuid

app = FastAPI()

# Database connection
def get_db():
    return psycopg2.connect(
        os.getenv("DATABASE_URL", "postgresql://user:password@postgres:5432/shopsphere")
    )

# Kafka producer
producer = KafkaProducer(
    bootstrap_servers=[os.getenv("KAFKA_BROKERS", "redpanda:9092")],
    value_serializer=lambda v: json.dumps(v).encode('utf-8')
)

class ShippingRequest(BaseModel):
    order_id: str
    address: dict
    items: list

class ShippingResponse(BaseModel):
    shipping_id: str
    order_id: str
    carrier: str
    tracking_number: str
    estimated_delivery: str
    cost: float

@app.on_event("startup")
def init_db():
    conn = get_db()
    cur = conn.cursor()
    cur.execute("""
        CREATE TABLE IF NOT EXISTS shipments (
            shipping_id VARCHAR(255) PRIMARY KEY,
            order_id VARCHAR(255) NOT NULL,
            carrier VARCHAR(100) NOT NULL,
            tracking_number VARCHAR(255) NOT NULL,
            status VARCHAR(50) NOT NULL DEFAULT 'pending',
            cost DECIMAL(10,2) NOT NULL,
            created_at TIMESTAMP DEFAULT NOW()
        );
    """)
    conn.commit()
    cur.close()
    conn.close()

@app.get("/health")
def health():
    return {"status": "healthy"}

@app.post("/shipping/calculate", response_model=ShippingResponse)
def calculate_shipping(request: ShippingRequest):
    # Simple shipping calculation
    total_weight = sum(item.get('weight', 1) * item.get('quantity', 1) for item in request.items)
    
    # Mock carriers
    carriers = ['UPS', 'FedEx', 'DHL']
    carrier = carriers[hash(request.order_id) % len(carriers)]
    
    # Calculate cost (simplified)
    base_cost = 10.0
    weight_cost = total_weight * 2.0
    cost = base_cost + weight_cost
    
    shipping_id = str(uuid.uuid4())
    tracking_number = f"{carrier}-{uuid.uuid4().hex[:12].upper()}"
    
    return ShippingResponse(
        shipping_id=shipping_id,
        order_id=request.order_id,
        carrier=carrier,
        tracking_number=tracking_number,
        estimated_delivery="3-5 business days",
        cost=cost
    )

@app.post("/shipping/book", response_model=ShippingResponse)
def book_shipping(request: ShippingRequest):
    # Calculate shipping
    shipping = calculate_shipping(request)
    
    # Save to database
    conn = get_db()
    cur = conn.cursor()
    cur.execute("""
        INSERT INTO shipments (shipping_id, order_id, carrier, tracking_number, cost)
        VALUES (%s, %s, %s, %s, %s)
    """, (shipping.shipping_id, shipping.order_id, shipping.carrier, 
          shipping.tracking_number, shipping.cost))
    conn.commit()
    cur.close()
    conn.close()
    
    # Publish event
    producer.send('shipping-events', {
        'order_id': shipping.order_id,
        'shipping_id': shipping.shipping_id,
        'carrier': shipping.carrier,
        'tracking_number': shipping.tracking_number,
        'timestamp': int(__import__('time').time())
    })
    
    return shipping

@app.get("/shipping/{order_id}")
def get_shipping(order_id: str):
    conn = get_db()
    cur = conn.cursor()
    cur.execute("""
        SELECT shipping_id, order_id, carrier, tracking_number, status, cost
        FROM shipments WHERE order_id = %s
    """, (order_id,))
    
    result = cur.fetchone()
    cur.close()
    conn.close()
    
    if not result:
        raise HTTPException(status_code=404, detail="Shipping not found")
    
    return {
        "shipping_id": result[0],
        "order_id": result[1],
        "carrier": result[2],
        "tracking_number": result[3],
        "status": result[4],
        "cost": float(result[5])
    }

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", 8080)))

