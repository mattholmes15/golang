from helper import validate_user_input

CONFERENCE_TICKETS = 50
conference_name = "Cat Conference"
remaining_tickets = 50
bookings = []

class UserData:
    def __init__(self, first_name, last_name, email_address, number_of_tickets):
        self.first_name = first_name
        self.last_name = last_name
        self.email_address = email_address
        self.number_of_tickets = number_of_tickets

def greet_users():
    print(f"Welcome to our {conference_name}!")
    print(f"conferenceTickets is {type(CONFERENCE_TICKETS).__name__}, remainingTickets is {type(remaining_tickets).__name__}, conferenceName is {type(conference_name).__name__}")
    
    print(f"Hello Booking App Users, welcome to the {conference_name}!")
    print(f"We have a total of {CONFERENCE_TICKETS} available, and {remaining_tickets} left.")

def get_first_names():
    first_names = []
    for booking in bookings:
        first_names.append(booking.first_name)
    return first_names

def get_user_input():
    first_name = input("What is your First name?\n")
    last_name = input("What is your last name?\n")
    email_address = input("What is your e-mail address?\n")
    user_tickets = int(input("How many tickets would you like?\n"))
    
    return first_name, last_name, email_address, user_tickets

def book_ticket(user_tickets, first_name, last_name, email_address):
    global remaining_tickets
    
    remaining_tickets = remaining_tickets - user_tickets
    
    user_data = UserData(
        first_name=first_name,
        last_name=last_name,
        email_address=email_address,
        number_of_tickets=user_tickets
    )
    
    bookings.append(user_data)
    
    print(f"Struct of Bookings is {bookings}")
    print(f"User {first_name} booked {user_tickets} tickets! You will recieve a confirmation e-mail at {email_address}")
    print(f"{remaining_tickets} tickets remaining for the {conference_name}!")

def send_ticket(user_tickets, first_name, last_name, email_address):
    import time
    time.sleep(10)
    # Sends ticket per e-mail
    ticket = f"{user_tickets} tickets for {first_name}, {last_name}"
    print("##########################")
    print(f"Sending ticket {ticket} to email address {email_address}...")
    print("##########################")

def main():
    greet_users()
    
    while True:
        first_name, last_name, email_address, user_tickets = get_user_input()
        
        is_valid_name, is_valid_email, is_valid_ticket_number = validate_user_input(
            first_name, last_name, email_address, user_tickets, remaining_tickets
        )
        
        if is_valid_name and is_valid_email and is_valid_ticket_number:
            book_ticket(user_tickets, first_name, last_name, email_address)
            
            # Note: goroutine functionality removed - sending ticket synchronously
            send_ticket(user_tickets, first_name, last_name, email_address)
            
            first_names = get_first_names()
            
            print(f"The following users have booked on: {first_names}")
            
            if remaining_tickets == 0:
                print("All tickets bought up!")
                break
        else:
            if not is_valid_name:
                print(f"Input valid data for User name, user entered {first_name} {last_name}, try again.")
            if not is_valid_email:
                print(f"input data invalid for email address, user entered {email_address}, try again.")
            if not is_valid_ticket_number:
                print(f"input data invalid for Ticket number, user entered {user_tickets}, try again.")

if __name__ == "__main__":
    main()

