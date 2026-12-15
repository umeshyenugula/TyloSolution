export type Role = 'STUDENT' | 'EVALUATOR' | 'ADMIN';

export interface User {
  id: string;
  email: string;
  role: Role;
  account_status: 'PENDING_VERIFICATION' | 'ACTIVE' | 'SUSPENDED' | 'DEACTIVATED';
  email_verified_at?: string;
  created_at: string;
}

export interface StudentProfile {
  user_id: string;
  full_name: string;
  phone: string;
  college: string;
  degree: string;
  department: string;
  academic_year: string;
  graduation_year: number;
  country: string;
  state: string;
  city: string;
  profile_image?: string;
  resume_path?: string;
  linkedin_url?: string;
  github_url?: string;
  portfolio_url?: string;
  bio?: string;
}

export interface TrackTopic {
  id: string;
  track_id: string;
  title: string;
  description: string;
  display_order: number;
}

export interface InternshipTrack {
  id: string;
  title: string;
  slug: string;
  domain: string;
  short_description: string;
  description: string;
  banner_path: string;
  enrollment_price_paise: number;
  currency: string;
  duration_label: string;
  duration_weeks: number;
  start_date: string;
  end_date: string;
  application_deadline: string;
  eligibility: string;
  prerequisites: string;
  learning_outcomes: string[];
  available_seats?: number;
  payment_policy: 'PAYMENT_BEFORE_REVIEW' | 'PAYMENT_AFTER_ACCEPTANCE' | 'EXEMPTION_ALLOWED';
  refund_policy_summary: string;
  status: string;
  is_featured: boolean;
  topics?: TrackTopic[];
}

export interface TrackApplication {
  id: string;
  track_id: string;
  student_id: string;
  status: string;
  eligibility_confirmed: boolean;
  statement_of_purpose: string;
  payment_exempt: boolean;
  exemption_reason?: string;
  admin_notes?: string;
  submitted_at: string;
  track_title?: string;
  student_name?: string;
  student_email?: string;
}

export interface ModuleResource {
  id: string;
  module_id: string;
  title: string;
  resource_type: 'PDF' | 'DOCX' | 'VIDEO_URL' | 'LINK';
  storage_key?: string;
  external_url?: string;
}

export interface CourseModule {
  id: string;
  track_id: string;
  title: string;
  description: string;
  content_html?: string;
  learning_objectives: string[];
  estimated_minutes: number;
  display_order: number;
  is_required: boolean;
  prerequisite_module_id?: string;
  version: number;
  is_archived: boolean;
  resources?: ModuleResource[];
}

export interface ModuleProgress {
  id: string;
  module_id: string;
  student_id: string;
  status: 'LOCKED' | 'NOT_STARTED' | 'IN_PROGRESS' | 'COMPLETED';
  first_accessed_at?: string;
  last_accessed_at?: string;
  access_count: number;
  completed_at?: string;
}

export interface Assignment {
  id: string;
  track_id: string;
  assignment_number: number;
  title: string;
  description: string;
  instructions: string;
  max_marks: number;
  passing_marks: number;
  deadline: string;
  submission_format: string;
  allowed_file_types: string[];
  max_file_size_bytes: number;
  allow_resubmission: boolean;
  is_mandatory: boolean;
  is_active: boolean;
}

export interface AssignmentSubmission {
  id: string;
  assignment_id: string;
  student_id: string;
  version: number;
  description: string;
  submission_url?: string;
  status: string;
  is_latest: boolean;
  submitted_at: string;
  student_name?: string;
  track_id?: string;
  assignment_title?: string;
  files?: Array<{ id: string; original_filename: string; storage_key: string; file_size_bytes: number }>;
}

export interface AssignmentEvaluation {
  id: string;
  submission_id: string;
  assignment_id: string;
  student_id: string;
  evaluator_id: string;
  marks_awarded: number;
  max_marks_snapshot: number;
  feedback: string;
  status: string;
  version: number;
  is_official: boolean;
  is_override: boolean;
  override_reason?: string;
  evaluated_at: string;
}

export interface ScoreSummary {
  track_id: string;
  student_id: string;
  total_modules: number;
  completed_modules: number;
  mandatory_modules_total: number;
  mandatory_modules_completed: number;
  total_assignments: number;
  submitted_assignments: number;
  evaluated_assignments: number;
  mandatory_assignments_total: number;
  mandatory_evaluated: number;
  earned_marks: number;
  max_marks: number;
  final_percentage: number;
  achievement_level: 'DIAMOND' | 'GOLD' | 'SILVER' | 'BRONZE' | 'NOT_QUALIFIED';
  certificate_eligible: boolean;
  ineligibility_reasons?: string[];
}

export interface Certificate {
  id: string;
  cid: string;
  student_id: string;
  track_id: string;
  student_name_snapshot: string;
  track_title_snapshot: string;
  duration_snapshot: string;
  final_percentage: number;
  achievement_level: string;
  status: 'VALID' | 'REVOKED' | 'SUPERSEDED';
  is_early_override: boolean;
  early_override_reason?: string;
  issued_at: string;
  verification_url: string;
  version: number;
}

export interface PublicCertificateView {
  cid: string;
  status: 'VALID' | 'REVOKED' | 'NOT_FOUND' | 'SUPERSEDED';
  student_name?: string;
  track_title?: string;
  duration?: string;
  achievement_level?: string;
  issue_date?: string;
  issuer: string;
  verification_reference: string;
  revocation_reason?: string;
  revoked_at?: string;
}

export interface PolicyVersion {
  id: string;
  policy_type: 'PRIVACY_POLICY' | 'TERMS' | 'REFUND_POLICY' | 'DATA_PROTECTION';
  title: string;
  version: string;
  content_markdown: string;
  effective_from: string;
}

export interface RefundRequestItem {
  id: string;
  transaction_id: string;
  order_id: string;
  student_id: string;
  requested_amount_paise: number;
  reason: string;
  status: string;
  reviewed_by?: string;
  review_reason?: string;
  reviewed_at?: string;
  created_at: string;
}

export interface RefundTransactionItem {
  id: string;
  refund_request_id: string;
  transaction_id: string;
  razorpay_refund_id: string;
  amount_paise: number;
  status: string;
  processed_at?: string;
  created_at: string;
}

export interface PaymentComplaint {
  id: string;
  complaint_ref: string;
  student_id: string;
  order_id?: string;
  transaction_id?: string;
  category: string;
  subject: string;
  description: string;
  gateway_reference?: string;
  amount_disputed_paise: number;
  status: 'OPEN' | 'UNDER_REVIEW' | 'RESOLVED' | 'CLOSED' | 'REJECTED';
  admin_notes?: string;
  resolution_summary?: string;
  handled_by?: string;
  resolved_at?: string;
  created_at: string;
  updated_at: string;
  student_name?: string;
  student_email?: string;
  razorpay_order_id?: string;
  receipt_number?: string;
  track_title?: string;
}

export interface PaymentDetail {
  order: {
    id: string;
    application_id: string;
    student_id?: string;
    track_id: string;
    razorpay_order_id: string;
    amount_paise: number;
    currency: string;
    status: string;
    receipt_number: string;
    consent_accepted?: boolean;
    consent_version?: string;
    created_at: string;
    updated_at?: string;
  };
  transaction?: {
    id: string;
    order_id?: string;
    razorpay_order_id?: string;
    razorpay_payment_id: string;
    amount_paise: number;
    currency?: string;
    status: string;
    gateway_method?: string;
    verified_at?: string;
    created_at?: string;
  };
  refund_request?: RefundRequestItem;
  refund_transaction?: RefundTransactionItem;
  complaints_count?: number;
  track_title: string;
  track_domain?: string;
  student_name: string;
  student_email?: string;
  application_status?: string;
}

export interface PagedResponse<T> {
  items: T[];
  total: number;
  limit: number;
  offset: number;
}

export interface CMSContent {
  section_key: string;
  title: string;
  content: Record<string, unknown>;
  is_published: boolean;
}
