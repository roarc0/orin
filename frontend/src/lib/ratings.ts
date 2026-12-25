import { Rating } from '$api/review/v1/review_pb.js';
export const grades = [
    { label: 'Again', value: Rating.AGAIN, style: 'btn-error' },
    { label: 'Hard', value: Rating.HARD, style: 'btn-warning' },
    { label: 'Good', value: Rating.GOOD, style: 'btn-success' },
    { label: 'Easy', value: Rating.EASY, style: 'btn-info' },
  ];
