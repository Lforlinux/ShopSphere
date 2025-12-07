const { Kafka } = require('kafkajs');

const kafka = new Kafka({
  clientId: 'notification-service',
  brokers: [process.env.KAFKA_BROKERS || 'redpanda:9092']
});

const consumer = kafka.consumer({ groupId: 'notification-service-group' });

// Mock notification sending
const sendEmail = async (to, subject, body) => {
  console.log(`[EMAIL] To: ${to}, Subject: ${subject}`);
  // In production: integrate with SendGrid, AWS SES, etc.
  return true;
};

const sendSMS = async (to, message) => {
  console.log(`[SMS] To: ${to}, Message: ${message}`);
  // In production: integrate with Twilio, AWS SNS, etc.
  return true;
};

const sendPush = async (userId, title, body) => {
  console.log(`[PUSH] User: ${userId}, Title: ${title}`);
  // In production: integrate with FCM, APNS, etc.
  return true;
};

const processNotification = async (event) => {
  const { type, data } = event;
  
  switch (type) {
    case 'order.created':
      await sendEmail(
        data.userEmail || 'user@example.com',
        'Order Confirmation',
        `Your order ${data.order_id} has been created.`
      );
      break;
      
    case 'order.completed':
      await sendEmail(
        data.userEmail || 'user@example.com',
        'Order Shipped',
        `Your order ${data.order_id} has been shipped!`
      );
      await sendSMS(
        data.userPhone || '+1234567890',
        `Your order ${data.order_id} has been shipped!`
      );
      break;
      
    case 'payment.failed':
      await sendEmail(
        data.userEmail || 'user@example.com',
        'Payment Failed',
        `Payment for order ${data.order_id} failed. Please try again.`
      );
      break;
      
    default:
      console.log(`Unknown event type: ${type}`);
  }
};

const run = async () => {
  await consumer.connect();
  await consumer.subscribe({ topics: ['order-events', 'payment-events'], fromBeginning: false });
  
  console.log('Notification service started, listening for events...');
  
  await consumer.run({
    eachMessage: async ({ topic, partition, message }) => {
      try {
        const event = JSON.parse(message.value.toString());
        await processNotification(event);
      } catch (error) {
        console.error('Error processing notification:', error);
      }
    },
  });
};

// Health check endpoint
const express = require('express');
const app = express();
app.get('/health', (req, res) => {
  res.json({ status: 'healthy' });
});

const PORT = process.env.PORT || 8080;
app.listen(PORT, () => {
  console.log(`Notification service health check on port ${PORT}`);
});

// Start Kafka consumer
run().catch(console.error);

