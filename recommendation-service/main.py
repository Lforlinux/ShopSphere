from fastapi import FastAPI
from pydantic import BaseModel
from typing import List
import psycopg2
import redis
import os
import numpy as np
from faiss import IndexFlatL2
import json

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

class RecommendationRequest(BaseModel):
    user_id: str
    product_id: str = None
    limit: int = 10

class RecommendedProduct(BaseModel):
    product_id: str
    score: float
    reason: str

class RecommendationResponse(BaseModel):
    products: List[RecommendedProduct]

@app.on_event("startup")
def init_db():
    conn = get_db()
    cur = conn.cursor()
    cur.execute("""
        CREATE TABLE IF NOT EXISTS user_interactions (
            user_id VARCHAR(255) NOT NULL,
            product_id VARCHAR(255) NOT NULL,
            interaction_type VARCHAR(50) NOT NULL,
            timestamp TIMESTAMP DEFAULT NOW(),
            PRIMARY KEY (user_id, product_id, interaction_type)
        );
        
        CREATE TABLE IF NOT EXISTS product_embeddings (
            product_id VARCHAR(255) PRIMARY KEY,
            embedding JSONB NOT NULL
        );
    """)
    conn.commit()
    cur.close()
    conn.close()

@app.get("/health")
def health():
    return {"status": "healthy"}

@app.post("/recommendations", response_model=RecommendationResponse)
def get_recommendations(request: RecommendationRequest):
    # Simple collaborative filtering
    # In production, use more sophisticated ML models
    
    conn = get_db()
    cur = conn.cursor()
    
    # Get user's interaction history
    cur.execute("""
        SELECT product_id, interaction_type
        FROM user_interactions
        WHERE user_id = %s
        ORDER BY timestamp DESC
        LIMIT 50
    """, (request.user_id,))
    
    user_interactions = cur.fetchall()
    
    if not user_interactions:
        # Cold start: return popular products
        cur.execute("""
            SELECT product_id, COUNT(*) as count
            FROM user_interactions
            GROUP BY product_id
            ORDER BY count DESC
            LIMIT %s
        """, (request.limit,))
        
        popular = cur.fetchall()
        recommendations = [
            RecommendedProduct(
                product_id=row[0],
                score=float(row[1]) / 100.0,  # Normalize
                reason="Popular product"
            )
            for row in popular
        ]
    else:
        # Find similar users (users who interacted with same products)
        interacted_products = [row[0] for row in user_interactions]
        placeholders = ','.join(['%s'] * len(interacted_products))
        
        cur.execute(f"""
            SELECT DISTINCT product_id
            FROM user_interactions
            WHERE product_id NOT IN ({placeholders})
            AND user_id IN (
                SELECT DISTINCT user_id
                FROM user_interactions
                WHERE product_id IN ({placeholders})
                AND user_id != %s
            )
            LIMIT %s
        """, interacted_products + interacted_products + [request.user_id, request.limit])
        
        similar_products = cur.fetchall()
        recommendations = [
            RecommendedProduct(
                product_id=row[0],
                score=0.8,  # Simplified score
                reason="Users with similar interests also viewed"
            )
            for row in similar_products
        ]
    
    cur.close()
    conn.close()
    
    return RecommendationResponse(products=recommendations[:request.limit])

@app.post("/interactions")
def record_interaction(user_id: str, product_id: str, interaction_type: str):
    conn = get_db()
    cur = conn.cursor()
    
    cur.execute("""
        INSERT INTO user_interactions (user_id, product_id, interaction_type)
        VALUES (%s, %s, %s)
        ON CONFLICT (user_id, product_id, interaction_type) 
        DO UPDATE SET timestamp = NOW()
    """, (user_id, product_id, interaction_type))
    
    conn.commit()
    cur.close()
    conn.close()
    
    return {"success": True}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=int(os.getenv("PORT", 8080)))

