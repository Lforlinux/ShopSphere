from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from typing import Optional, List
import psycopg2
import redis
import os
from decimal import Decimal

app = FastAPI()

# Database connection
def get_db():
    return psycopg2.connect(
        os.getenv("DATABASE_URL", "postgresql://user:password@postgres:5432/shopsphere")
    )

# Redis connection
redis_client = redis.Redis(
    host=os.getenv("REDIS_HOST", "redis"),
    port=int(os.getenv("REDIS_PORT", 6379)),
    decode_responses=True
)

class PriceRequest(BaseModel):
    product_id: str
    quantity: int
    user_id: Optional[str] = None
    currency: str = "USD"

class DiscountRequest(BaseModel):
    code: str
    amount: float
    user_id: str

class PriceResponse(BaseModel):
    base_price: float
    tax: float
    discount: float
    final_price: float
    currency: str
    discount_code: Optional[str] = None

@app.on_event("startup")
def init_db():
    conn = get_db()
    cur = conn.cursor()
    cur.execute("""
        CREATE TABLE IF NOT EXISTS discounts (
            code VARCHAR(50) PRIMARY KEY,
            discount_percent DECIMAL(5,2),
            discount_amount DECIMAL(10,2),
            valid_until TIMESTAMP,
            usage_limit INTEGER
        );
        
        CREATE TABLE IF NOT EXISTS discount_usage (
            code VARCHAR(50),
            user_id VARCHAR(255),
            used_at TIMESTAMP DEFAULT NOW(),
            PRIMARY KEY (code, user_id)
        );
    """)
    conn.commit()
    cur.close()
    conn.close()

@app.get("/health")
def health():
    return {"status": "healthy"}

@app.post("/calculate", response_model=PriceResponse)
def calculate_price(request: PriceRequest):
    # Get base price from cache or product service
    cache_key = f"price:{request.product_id}"
    base_price = redis_client.get(cache_key)
    
    if not base_price:
        # In production, fetch from product service
        base_price = 99.99  # Default
        redis_client.setex(cache_key, 3600, base_price)
    else:
        base_price = float(base_price)
    
    total_base = base_price * request.quantity
    
    # Calculate tax (simplified - 10%)
    tax_rate = 0.10
    tax = total_base * tax_rate
    
    # Apply discounts
    discount = 0.0
    discount_code = None
    
    if request.user_id:
        # Check for user-specific discounts
        user_discount = redis_client.get(f"user_discount:{request.user_id}")
        if user_discount:
            discount = float(user_discount)
    
    final_price = total_base + tax - discount
    
    return PriceResponse(
        base_price=total_base,
        tax=tax,
        discount=discount,
        final_price=final_price,
        currency=request.currency,
        discount_code=discount_code
    )

@app.post("/discount/apply", response_model=PriceResponse)
def apply_discount(request: DiscountRequest):
    conn = get_db()
    cur = conn.cursor()
    
    # Check if discount code exists and is valid
    cur.execute("""
        SELECT discount_percent, discount_amount, valid_until, usage_limit
        FROM discounts WHERE code = %s
    """, (request.code,))
    
    result = cur.fetchone()
    if not result:
        raise HTTPException(status_code=404, detail="Discount code not found")
    
    discount_percent, discount_amount, valid_until, usage_limit = result
    
    # Check validity
    if valid_until and valid_until < cur.execute("SELECT NOW()").fetchone()[0]:
        raise HTTPException(status_code=400, detail="Discount code expired")
    
    # Check usage limit
    cur.execute("SELECT COUNT(*) FROM discount_usage WHERE code = %s", (request.code,))
    usage_count = cur.fetchone()[0]
    if usage_limit and usage_count >= usage_limit:
        raise HTTPException(status_code=400, detail="Discount code usage limit reached")
    
    # Calculate discount
    if discount_percent:
        discount = request.amount * (discount_percent / 100)
    else:
        discount = discount_amount
    
    # Record usage
    cur.execute("""
        INSERT INTO discount_usage (code, user_id)
        VALUES (%s, %s)
        ON CONFLICT DO NOTHING
    """, (request.code, request.user_id))
    conn.commit()
    
    cur.close()
    conn.close()
    
    return PriceResponse(
        base_price=request.amount,
        tax=0,
        discount=discount,
        final_price=request.amount - discount,
        currency="USD",
        discount_code=request.code
    )

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", 8080)))

