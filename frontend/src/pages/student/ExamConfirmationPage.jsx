import { Navigate, useParams } from 'react-router-dom';

export default function ExamConfirmationPage() {
  const { id } = useParams();
  return <Navigate to={`/student/dashboard?verify=${id}`} replace />;
}
