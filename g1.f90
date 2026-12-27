! G1: translates to A2 the part of Go in which g2.go is written. Written in the Fortran of F0, on top of first_stage.f90 and
! small_language.f90.
!
! In this Go there are int, bool and string, constants, arrays of int outside of functions, functions with at most one result, if,
! for with a condition or with three parts, return, := = += -= ++ -- and all operators but | ^ &^ and the minus of a single value.
! A string is an argument or a constant. Its bytes are read as int(s[i]). A name inside a function has one meaning at a time.
! Everything else is rejected. Every index, every division and every shift is checked while the program runs.
program g1
  use first_stage
  use small_language
  implicit none

  ! The words of the language and the functions of the host, in the order of enter_words
  integer, parameter :: w_package = 1, w_const = 2, w_var = 3, w_func = 4, w_if = 5, w_else = 6, w_for = 7, w_return = 8
  integer, parameter :: w_iota = 9, w_len = 10, w_true = 11, w_false = 12, w_int = 13, w_string = 15
  integer, parameter :: w_get_byte = 16

  integer, parameter :: t_string = t_array, t_byte = 5
  integer :: i

  call begin()
  call enter_words('package const var func if else for return iota len true false int bool string ')
  call enter_words('get_byte put_byte put_error_byte stop ')
  call read_tokens()
  call begin_program(w_string, t_truth)
  call host_functions(w_get_byte)
  do while (kind /= k_end)
    call declaration()
  end do
  do i = 1, names                                ! now all functions are known
    if (class(i) == c_function .and. place(i) /= 0) call function_body(i)
  end do
  call out_end(globals)

contains

  ! ====== Tokens ======

  subroutine end_line()                          ! a semicolon if the last token of the line can end a statement
    if (tokens > 0) then
      call go_to(tokens)
      if (kind == k_number .or. kind == k_text .or. kind == k_name .and. value >= w_return .or. is(')') .or. is(']') &
        .or. is('}') .or. is('++') .or. is('--')) call add_token(ichar(';') + 256, 0)
      line = token_line(tokens)
    end if
  end subroutine end_line

  subroutine read_tokens()
    integer :: c, lines
    call read_source()
    c = source(at)
    lines = 1
    do while (c >= 0)
      line = lines
      if (c == ichar(' ') .or. c == 9) then
        at = at + 1
      else if (c == line_end) then
        call end_line()
        lines = lines + 1
        at = at + 1
      else if (is_digit(c)) then
        if (c == ichar('0') .and. is_digit(source(at + 1))) call error('unknown number')
        call read_number()
      else if (is_letter(c)) then
        call read_name()
      else if (c == quote) then
        call read_character()
      else if (c == ichar('"')) then
        call read_text(.false.)
      else if (c == ichar('/') .and. source(at + 1) == ichar('/')) then
        call skip_line()
      else
        call read_symbol('== != <= >= := += -= && || << >> ++ -- ')
      end if
      c = source(at)
    end do
    call add_token(k_end, 0)
  end subroutine read_tokens

  ! ====== Expressions ======

  recursive subroutine expression(wanted)
    integer, intent(in) :: wanted
    call binary(1)
    call to_value(wanted)
  end subroutine expression

  recursive subroutine in_parentheses(wanted)
    integer, intent(in) :: wanted
    call expect('(')
    call expression(wanted)
    call expect(')')
  end subroutine in_parentheses

  recursive subroutine arguments(name)           ! of a call
    integer, intent(in) :: name
    integer :: signature, pushed
    signature = 1
    pushed = 0
    call expect('(')
    call take(')')
    do while (.not. taken)
      call binary(1)
      call push_argument()
      signature = signature_with(signature, x_type)
      pushed = pushed + bytes(x_type)
      call take_end(')')
    end do
    call end_call(name, signature, pushed)
  end subroutine arguments

  recursive subroutine named(name)               ! a call, name[index], a variable or a constant
    integer, intent(in) :: name
    if (is('(')) then
      call arguments(name)
    else if (is('[')) then
      call next_token()
      call expression(t_number)
      call expect(']')
      if (local_place(name) /= 0) then
        call argument_element(name, 0)
        call out_line('load8 t0 t0 0')
        call set_value(t_byte)
      else
        if (class(name) /= c_array) call error('no array')
        call element(t_number, place(name), size(name))
      end if
    else
      call variable(name)
    end if
  end subroutine named

  recursive subroutine primary()
    integer :: name, word
    word = 0
    if (kind == k_name .and. value <= w_string) word = value
    if (kind == k_number) then
      call set_number(value)
      call next_token()
    else if (kind == k_text) then
      call out_text(value, '')
      call set_value(t_string)
      call next_token()
    else if (is('(')) then
      call next_token()
      call binary(1)
      call expect(')')
    else if (word == w_true .or. word == w_false) then
      call out_number('set t0 ', w_false - word)
      call set_value(t_truth)
      call next_token()
    else if (word == w_len) then
      call next_token()
      call in_parentheses(t_string)
      call out_line('copy t0 t1')
      call set_value(t_number)
    else if (word == w_int) then
      call next_token()
      call in_parentheses(t_byte)
      x_type = t_number
    else
      call take_name(name)
      call named(name)
    end if
  end subroutine primary

  recursive subroutine unary()
    if (is('!')) then
      call next_token()
      call unary()
      call invert()
    else
      call primary()
    end if
  end subroutine unary

  pure function level() result(r)            ! of the operator that stands here, 0 if there is none
    integer :: r
    r = 0
    if (is('||')) r = 1
    if (is('&&')) r = 2
    if (is('==') .or. is('!=')) r = 3
    if (is('<') .or. is('>') .or. is('<=') .or. is('>=')) r = 3
    if (is('+') .or. is('-')) r = 4
    if (is('*') .or. is('/') .or. is('%')) r = 5
    if (is('&') .or. is('<<') .or. is('>>')) r = 5
  end function level

  recursive subroutine binary(least)             ! operators of this level and higher ones
    integer, intent(in) :: least
    integer :: operator, present, label
    call unary()
    present = level()
    do while (present >= least)
      operator = kind
      call left_side(present, label)
      call binary(present + 1)
      call right_side(present, label, operator)
      present = level()
    end do
  end subroutine binary

  ! ====== Statements ======

  recursive subroutine definition()              ! name := value
    integer :: name, its_place
    call take_name(name)
    call next_token()
    call binary(1)
    if (x_type /= t_number .and. x_type /= t_truth) call error('a single value expected')
    call to_value(x_type)
    call new_copy(its_place)
    call new_local(name, its_place, x_type)
  end subroutine definition

  recursive subroutine assignment()              ! = += -= ++ -- to the place in x
    integer :: operator, wanted, base, distance, label
    operator = kind
    wanted = x_type
    base = x_base
    distance = x_distance
    call push_place()
    if (is('=')) then
      call next_token()
      call expression(wanted)
    else
      if (.not. is('+=') .and. .not. is('-=') .and. .not. is('++') .and. .not. is('--')) call error('assignment expected')
      call left_side(3, label)
      if (operator/256 - 1 == ichar('=')) then
        call expression(t_number)
      else
        call set_number(1)
      end if
      call right_side(3, label, mod(operator, 256) + 256)
    end if
    call store(base, distance)
  end subroutine assignment

  recursive subroutine simple_statement()        ! a call, a definition or an assignment
    integer :: name
    if (is_definition()) then
      call definition()
    else
      call take_name(name)
      if (is('(')) then
        call arguments(name)
      else
        call named(name)
        call assignment()
      end if
    end if
  end subroutine simple_statement

  pure function is_definition() result(yes)
    logical :: yes
    yes = kind == k_name .and. token_kind(token + 1) == ichar(':') + 256 + 256*ichar('=')
  end function is_definition

  recursive subroutine condition(label)          ! jumps if it is false
    integer, intent(in) :: label
    call expression(t_truth)
    call out_number('jump_is t0 0 l', label)
  end subroutine condition

  recursive subroutine if_statement()
    integer :: other, behind
    call new_label(other)
    call new_label(behind)
    call condition(other)
    call block()
    call out_number('jump l', behind)
    call out_number(':l', other)
    call take_word(w_else)
    if (taken) then
      call take_word(w_if)
      if (taken) then
        call if_statement()
      else
        call block()
      end if
    end if
    call out_number(':l', behind)
  end subroutine if_statement

  recursive subroutine for_statement()           ! the last of three parts stands before the block and is reached by a jump
    integer :: top, step, body, behind, count
    count = locals
    call new_label(top)
    call new_label(behind)
    step = top
    if (is_definition()) then
      call new_label(step)
      call new_label(body)
      call simple_statement()
      call expect(';')
    end if
    call out_number(':l', top)
    call condition(behind)
    if (step /= top) then
      call expect(';')
      call out_number('jump l', body)
      call out_number(':l', step)
      call simple_statement()
      call out_number('jump l', top)
      call out_number(':l', body)
    end if
    call block()
    call out_number('jump l', step)
    call out_number(':l', behind)
    call leave_scope(count)
  end subroutine for_statement

  recursive subroutine statement()
    integer :: word
    word = 0
    if (kind == k_name .and. value <= w_string) word = value
    if (word /= 0) call next_token()
    if (word == w_if) then
      call if_statement()
    else if (word == w_for) then
      call for_statement()
    else if (word == w_return) then
      if (result_type /= t_none) call expression(result_type)
      call out_leave()
    else if (word /= 0) then
      call error('statement expected')
    else
      call simple_statement()
    end if
  end subroutine statement

  recursive subroutine block()
    integer :: count
    count = locals
    call expect('{')
    call take('}')
    do while (.not. taken)
      call statement()
      if (.not. is('}')) call expect(';')
      call take('}')
    end do
    call leave_scope(count)
  end subroutine block

  ! ====== Declarations ======

  subroutine take_type(t)                        ! t = t_none if no type stands here
    integer, intent(out) :: t
    t = t_none
    if (kind /= k_name .or. value < w_int .or. value > w_string) return
    t = value - w_int + t_number
    call next_token()
  end subroutine take_type

  subroutine constants()                         ! ( A = 5, one in each line, or A = iota, then names that count on )
    integer :: name, n, count
    logical :: counting
    count = 0
    counting = .false.
    call expect('(')
    call take(')')
    do while (.not. taken)
      call take_name(name)
      call take('=')
      if (taken) then
        counting = is_word(w_iota)
        if (.not. counting) call constant(n)
        if (counting) call next_token()
      else if (.not. counting) then
        call error('value expected')
      end if
      if (counting) n = count
      call new_global(name, c_constant, n)
      count = count + 1
      call expect(';')
      call take(')')
    end do
  end subroutine constants

  subroutine variables()                         ! outside of functions: a, b [5]int
    integer :: elements, t, i
    taken = .true.
    do while (taken)                             ! the names wait for their type
      locals = locals + 1
      call limit(locals, name_limit)
      call take_name(local_name(locals))
      call take(',')
    end do
    elements = 0
    call take('[')
    if (taken) then
      call constant(elements)
      call expect(']')
      if (elements == 0) call error('unknown length')
    end if
    call take_type(t)
    if (t == t_none .or. t == t_string .or. elements > 0 .and. t /= t_number) call error('unknown type')
    do i = 1, locals
      call new_variable(local_name(i), t, elements)
    end do
    locals = 0
  end subroutine variables

  subroutine head(signature, its_result)         ! (n int, s string) int
    integer, intent(out) :: signature, its_result
    integer :: name, t
    signature = 1
    call expect('(')
    call take(')')
    do while (.not. taken)
      call take_name(name)
      call take_type(t)
      if (t == t_none) call error('type expected')
      call new_argument(name, t)
      signature = signature_with(signature, t)
      call take_end(')')
    end do
    call take_type(its_result)
    if (its_result == t_string) call error('a string cannot be a result')
  end subroutine head

  subroutine function_head()
    integer :: name, signature, its_result
    call take_name(name)
    call new_global(name, c_function, token)
    call head(signature, its_result)
    call end_head(name, signature, its_result)
  end subroutine function_head

  subroutine function_body(name)
    integer, intent(in) :: name
    integer :: signature, label
    call go_to(place(name))
    call head(signature, result_type)
    call begin_body(label)
    call block()
    call end_body(name, label)
  end subroutine function_body

  subroutine declaration()
    integer :: name, word
    word = 0
    if (kind == k_name) word = value
    call next_token()
    if (word == w_package) then
      call take_name(name)
    else if (word == w_const) then
      call constants()
    else if (word == w_var) then
      call variables()
    else if (word == w_func) then
      call function_head()
    else
      call error('declaration expected')
    end if
    call expect(';')
  end subroutine declaration

end program g1
