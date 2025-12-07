const express = require('express');
const redis = require('redis');
const { v4: uuidv4 } = require('uuid');

const app = express();
app.use(express.json());

const redisClient = redis.createClient({
  url: process.env.REDIS_URL || 'redis://redis:6379'
});

redisClient.on('error', (err) => console.log('Redis Client Error', err));
redisClient.connect();

// Health check
app.get('/health', (req, res) => {
  res.json({ status: 'healthy' });
});

// Get cart
app.get('/cart/:userId', async (req, res) => {
  try {
    const cartKey = `cart:${req.params.userId}`;
    const cart = await redisClient.get(cartKey);
    
    if (!cart) {
      return res.json({ items: [], total: 0 });
    }
    
    res.json(JSON.parse(cart));
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

// Add item to cart
app.post('/cart/:userId/items', async (req, res) => {
  try {
    const { productId, quantity, price } = req.body;
    const cartKey = `cart:${req.params.userId}`;
    
    let cart = await redisClient.get(cartKey);
    cart = cart ? JSON.parse(cart) : { items: [], total: 0 };
    
    // Check if item already exists
    const existingItemIndex = cart.items.findIndex(item => item.productId === productId);
    
    if (existingItemIndex >= 0) {
      cart.items[existingItemIndex].quantity += quantity;
    } else {
      cart.items.push({
        id: uuidv4(),
        productId,
        quantity,
        price
      });
    }
    
    // Recalculate total
    cart.total = cart.items.reduce((sum, item) => sum + (item.price * item.quantity), 0);
    
    await redisClient.setEx(cartKey, 86400, JSON.stringify(cart)); // 24h TTL
    
    res.json(cart);
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

// Update item quantity
app.put('/cart/:userId/items/:itemId', async (req, res) => {
  try {
    const { quantity } = req.body;
    const cartKey = `cart:${req.params.userId}`;
    
    let cart = await redisClient.get(cartKey);
    if (!cart) {
      return res.status(404).json({ error: 'Cart not found' });
    }
    
    cart = JSON.parse(cart);
    const item = cart.items.find(item => item.id === req.params.itemId);
    
    if (!item) {
      return res.status(404).json({ error: 'Item not found' });
    }
    
    item.quantity = quantity;
    cart.total = cart.items.reduce((sum, item) => sum + (item.price * item.quantity), 0);
    
    await redisClient.setEx(cartKey, 86400, JSON.stringify(cart));
    
    res.json(cart);
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

// Remove item from cart
app.delete('/cart/:userId/items/:itemId', async (req, res) => {
  try {
    const cartKey = `cart:${req.params.userId}`;
    
    let cart = await redisClient.get(cartKey);
    if (!cart) {
      return res.status(404).json({ error: 'Cart not found' });
    }
    
    cart = JSON.parse(cart);
    cart.items = cart.items.filter(item => item.id !== req.params.itemId);
    cart.total = cart.items.reduce((sum, item) => sum + (item.price * item.quantity), 0);
    
    await redisClient.setEx(cartKey, 86400, JSON.stringify(cart));
    
    res.json(cart);
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

// Clear cart
app.delete('/cart/:userId', async (req, res) => {
  try {
    const cartKey = `cart:${req.params.userId}`;
    await redisClient.del(cartKey);
    res.json({ message: 'Cart cleared' });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

const PORT = process.env.PORT || 8080;
app.listen(PORT, () => {
  console.log(`Cart service running on port ${PORT}`);
});

