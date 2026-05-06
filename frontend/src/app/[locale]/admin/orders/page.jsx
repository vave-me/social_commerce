import OrdersManagement from './OrdersManagement.client';

export const metadata = {
  title: 'Orders & Payments Management - Admin',
  description: 'Manage orders and payment transactions',
};

export default function OrdersManagementPage() {
  return <OrdersManagement />;
}