const express = require('express');
const { Kafka } = require('kafkajs');
const { v4: uuidv4 } = require('uuid');

const app = express();
app.use(express.json());

// Kafka setup
const kafka = new Kafka({
  clientId: 'payment-service',
  brokers: [process.env.KAFKA_BROKERS || 'redpanda:9092']
});

const producer = kafka.producer();
producer.connect();

// Mock payment processing
const processPayment = async (orderId, amount, paymentMethod) => {
  // Simulate payment processing delay
  await new Promise(resolve => setTimeout(resolve, 1000));
  
  // Mock: 90% success rate
  const success = Math.random() > 0.1;
  
  return {
    paymentId: uuidv4(),
    status: success ? 'completed' : 'failed',
    amount,
    orderId
  };
};

// Health check
app.get('/health', (req, res) => {
  res.json({ status: 'healthy' });
});

// Process payment
app.post('/payments', async (req, res) => {
  try {
    const { orderId, amount, paymentMethod } = req.body;
    
    if (!orderId || !amount) {
      return res.status(400).json({ error: 'orderId and amount are required' });
    }
    
    const payment = await processPayment(orderId, amount, paymentMethod || 'card');
    
    // Publish payment event
    await producer.send({
      topic: 'payment-events',
      messages: [{
        key: payment.paymentId,
        value: JSON.stringify({
          orderId: payment.orderId,
          paymentId: payment.paymentId,
          amount: payment.amount,
          status: payment.status,
          timestamp: Date.now()
        })
      }]
    });
    
    res.json(payment);
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

// Webhook endpoint (for Stripe/PayPal)
app.post('/webhooks', async (req, res) => {
  try {
    const { type, data } = req.body;
    
    // Handle webhook events
    console.log('Webhook received:', type, data);
    
    // Publish webhook event
    await producer.send({
      topic: 'payment-events',
      messages: [{
        value: JSON.stringify({
          type,
          data,
          timestamp: Date.now()
        })
      }]
    });
    
    res.json({ received: true });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

// Get payment status
app.get('/payments/:paymentId', async (req, res) => {
  // In production, fetch from database
  res.json({
    paymentId: req.params.paymentId,
    status: 'completed',
    amount: 0
  });
});

const PORT = process.env.PORT || 8080;
app.listen(PORT, () => {
  console.log(`Payment service running on port ${PORT}`);
});

