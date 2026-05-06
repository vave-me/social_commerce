import UserManagement from './UserManagement.client';

export const metadata = {
  title: 'User Management - Admin',
  description: 'Manage platform users and permissions',
};

export default function UserManagementPage({ params: { locale } }) {
  return <UserManagement locale={locale} />;
}