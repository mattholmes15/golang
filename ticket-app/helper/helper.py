def validate_user_input(first_name, last_name, email_address, user_tickets, remaining_tickets):
    is_valid_name = len(first_name) >= 2 and len(last_name) >= 2
    is_valid_email = "@" in email_address
    is_valid_ticket_number = user_tickets > 0 and user_tickets <= remaining_tickets
    return is_valid_name, is_valid_email, is_valid_ticket_number

