! G3 translates itself to the same bytes, also when the usual Go compiler has built it, and test programs in tests/g3 that use the library of Go:
!   NAME.go            has to give NAME.expected
!   rejected_NAME.go   has to be rejected with status 1 and a message
!   stopped_NAME.go    has to stop with status 2 and the message NAME.expected
program stage_3
  use fortseed_language, only: needs
  use fortseed_tools, only: build, fail, newline, next_processor, number_text, output_of, processor, read_file, run, starter, work
  implicit none
  character(len=*), parameter :: sources = 'g3/text.go g3/constants.go g3/types.go g3/output.go g3/operands.go g3/operators.go '// &
                                 'g3/expressions.go g3/calls.go g3/statements.go g3/declarations.go g3/main.go'
  character(len=:), allocatable :: names
  logical :: has_usual
  integer :: count, length

  has_usual = needs('go')
  if (has_usual) call run('mkdir -p build/usual && cp '//sources//' host.go build/usual && cd build/usual && go build -o ../host-g3 *.go')
  do while (next_processor())
    call run('sh bootstrap.sh '//processor//' library')
    call run('cat '//sources//' | '//starter//build//'/g3 | cmp - '//build//'/g3.a2')
    if (has_usual) call run('cat '//sources//' | build/host-g3 | cmp - '//build//'/g3.a2')
    names = output_of('ls tests/g3/*.go')
    count = 0
    do while (len(names) > 0)
      length = index(names, newline)
      call test(names(len('tests/g3/') + 1:length - 4))
      names = names(length + 1:)
      count = count + 1
    end do
    write (*, '(a)') number_text(count)//' programs passed with g3 on '//processor
  end do

contains

  subroutine test(name)
    character(len=*), intent(in) :: name
    character(len=:), allocatable :: output, expected, folder
    integer :: status, wanted

    if (index(name, 'rejected_') == 1) then
      output = output_of(starter//build//'/g3 < tests/g3/'//name//'.go 2>&1 > /dev/null', status)
      if (status /= 1 .or. len(output) == 0) call fail(name//': status '//number_text(status)//' instead of 1', output)
      return
    end if
    folder = name//'.program.folder'                 ! not only the name: one is library, as the folder of Go's library
    call run('mkdir '//work//'/'//folder//' && cp tests/g3/'//name//'.go '//work//'/'//folder)
    call run('sh tools/program.sh '//processor//' '//work//'/program '//folder//' '//work)
    wanted = 0
    if (index(name, 'stopped_') == 1) then
      wanted = 2
      output = output_of('timeout 60 '//starter//work//'/program < /dev/null 2>&1 > /dev/null', status)
    else
      output = output_of('timeout 60 '//starter//work//'/program < /dev/null', status)
    end if
    expected = read_file('tests/g3/'//name//'.expected')
    if (len(output) /= len(expected) .or. output /= expected) call fail(name//': other output', output)
    if (status /= wanted) call fail(name//': status '//number_text(status)//' instead of '//number_text(wanted))
  end subroutine test
end program stage_3
